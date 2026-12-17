package panel

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/netip"
	"regexp"
	"slices"
	"time"

	"github.com/mhsnzar309-netizen/DNS-MI/internal/config"
	"github.com/mhsnzar309-netizen/DNS-MI/internal/store"
)

var probeName = regexp.MustCompile(`^[a-f0-9]{32}\.dns-ui-check\.example\.com$`)

func linkActive(date string) bool {
	d, err := time.ParseInLocation("2006-01-02", date, time.Local)
	return err == nil && time.Now().Before(d.AddDate(0, 0, 1))
}

func (w *webServer) issueInvite(rw http.ResponseWriter, r *http.Request) {
	w.clientMu.Lock()
	defer w.clientMu.Unlock()
	c, err := w.p.DB.Client(pathID(r))
	if err != nil || clientBlocked(c) || !config.LoadGeneral(w.p.DB).Whitelist {
		writeErr(rw, 400, "Enable the whitelist and select an active client.")
		return
	}
	if !linkActive(c.Expires) {
		writeErr(rw, 400, "Save a valid expiry date first.")
		return
	}
	token := store.RandomString(32)
	digest := sha256.Sum256([]byte(token))
	_, err = w.p.DB.W.Exec(`INSERT INTO client_links(client_id,digest,expires) VALUES(?,?,?) ON CONFLICT(client_id) DO UPDATE SET digest=excluded.digest,expires=excluded.expires`, c.ID, digest[:], c.Expires)
	if err != nil {
		writeErr(rw, 500, "Could not create link")
		return
	}
	w.audit(r, "change", "IP link created", c.Name, "issued")
	rw.Header().Set("Cache-Control", "no-store")
	writeJSON(rw, map[string]string{"token": token, "expires": c.Expires})
}

func (w *webServer) registerIP(rw http.ResponseWriter, r *http.Request) {
	rw.Header().Set("Cache-Control", "no-store")
	rw.Header().Set("Referrer-Policy", "no-referrer")
	ip := clientIP(r)
	switch r.Method {
	case "GET":
		w.page(rw, r, "register.html")
		return
	case "HEAD":
		return
	case "POST":
	default:
		rw.WriteHeader(405)
		return
	}
	r.Body = http.MaxBytesReader(rw, r.Body, 1024)
	var in struct{ Token, IP, Probe string }
	if readJSON(r, &in) != nil || len(in.Token) != 43 {
		writeErr(rw, 400, "Invalid link")
		return
	}
	key := sha256.Sum256([]byte(in.Token))
	w.clientMu.Lock()
	defer w.clientMu.Unlock()
	var id int64
	var end string
	if err := w.p.DB.R.QueryRow("SELECT client_id,expires FROM client_links WHERE digest=?", key[:]).Scan(&id, &end); err != nil || !linkActive(end) {
		writeErr(rw, 410, "Link expired or invalid")
		return
	}
	c, err := w.p.DB.Client(id)
	if err != nil || !linkActive(c.Expires) || clientBlocked(c) || !config.LoadGeneral(w.p.DB).Whitelist {
		writeErr(rw, 403, "Access unavailable")
		return
	}
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) {
		writeErr(rw, 400, "Connect directly from a public IP")
		return
	}
	today := time.Now().Format("2006-01-02")
	if c.ChangedDay != today {
		c.Changes = 0
	}
	registered := slices.Contains(c.IPs, ip.String())
	if in.Probe != "" {
		if !registered || !probeName.MatchString(in.Probe) {
			writeErr(rw, 403, "Invalid probe")
			return
		}
		for _, q := range w.p.Logs.LastQueries(5000) {
			if q.Name == in.Probe && q.Client == ip.String() && q.TS > time.Now().Add(-30*time.Second).UnixMilli() && q.Rcode == 0 {
				writeJSON(rw, map[string]bool{"seen": true})
				return
			}
		}
		writeJSON(rw, map[string]bool{"seen": false})
		return
	}
	if in.IP == "" {
		writeJSON(rw, map[string]any{"ip": ip.String(), "expires": min(end, c.Expires), "used": c.UsedBytes, "limit": c.LimitGB, "registered": registered, "slots": c.Slots, "count": len(c.IPs), "left": max(0, c.Daily-c.Changes), "name": c.Name, "speed": c.SpeedMbps})
		return
	}
	if in.IP != ip.String() {
		writeErr(rw, 409, "IP changed")
		return
	}
	if registered {
		writeJSON(rw, map[string]bool{"ok": true})
		return
	}
	if c.Changes >= c.Daily {
		writeErr(rw, 429, "Daily limit reached")
		return
	}
	clients, err := w.p.DB.Clients()
	if err != nil {
		writeErr(rw, 500, "Cannot check addresses")
		return
	}
	for _, other := range clients {
		if other.ID == id {
			continue
		}
		for _, s := range other.IPs {
			a, _ := netip.ParseAddr(s)
			p, _ := netip.ParsePrefix(s)
			if a.Unmap() == ip || p.Contains(ip) || (ip.Is4() && p.Contains(netip.AddrFrom16(ip.As16()))) {
				writeErr(rw, 409, "Address already registered")
				return
			}
		}
	}
	c.IPs = append(c.IPs, ip.String())
	c.IPs = c.IPs[max(0, len(c.IPs)-max(1, c.Slots)):]
	raw, _ := json.Marshal(c.IPs)
	if _, err = w.p.DB.W.Exec("UPDATE clients SET ips=?,changes=?,changed_day=? WHERE id=?", string(raw), c.Changes+1, today, id); err != nil {
		writeErr(rw, 500, "Cannot save address")
		return
	}

	w.p.Rebuild()
	w.audit(r, "change", "IP registered", c.Name, "saved")
	writeJSON(rw, map[string]bool{"ok": true})
}
