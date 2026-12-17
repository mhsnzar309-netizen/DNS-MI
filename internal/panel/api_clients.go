package panel

import (
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/mhsnzar309-netizen/DNS-MI/internal/store"
)

type clientOut struct {
	*store.Client
	CCs       []string `json:"ccs"`
	Blocked   bool     `json:"blocked"`
	Throttled bool     `json:"throttled"`
}

func (w *webServer) clientView(c *store.Client) clientOut {
	o := clientOut{Client: c, Blocked: clientBlocked(c)}
	o.Throttled = !o.Blocked && c.LimitGB > 0 && float64(c.UsedBytes) >= c.LimitGB*1e9
	for _, ip := range c.IPs {
		s := ip
		if p, err := netip.ParsePrefix(ip); err == nil {
			s = p.Addr().String()
		}
		cc := ""
		if a, err := netip.ParseAddr(s); err == nil {
			cc = w.p.Country(a)
		}
		o.CCs = append(o.CCs, cc)
	}
	if o.CCs == nil {
		o.CCs = []string{}
	}
	return o
}

func (w *webServer) listClients(rw http.ResponseWriter, r *http.Request) {
	cs, err := w.p.DB.Clients()
	if err != nil {
		writeErr(rw, 500, err.Error())
		return
	}
	out := make([]clientOut, 0, len(cs))
	for _, c := range cs {
		out = append(out, w.clientView(c))
	}
	writeJSON(rw, out)
}

func (w *webServer) getClient(rw http.ResponseWriter, r *http.Request) {
	c, err := w.p.DB.Client(pathID(r))
	if err != nil {
		writeErr(rw, 404, "no such client")
		return
	}
	writeJSON(rw, w.clientView(c))
}

func (w *webServer) saveClient(rw http.ResponseWriter, r *http.Request) {
	w.clientMu.Lock()
	defer w.clientMu.Unlock()
	var in store.Client
	if err := readJSON(r, &in); err != nil {
		writeErr(rw, 400, err.Error())
		return
	}
	id := pathID(r)
	c := &store.Client{Reset: "month"}
	if id != 0 {
		var err error
		if c, err = w.p.DB.Client(id); err != nil {
			writeErr(rw, 404, "no such client")
			return
		}
	}
	c.Name = strings.TrimSpace(in.Name)
	if c.Name == "" {
		writeErr(rw, 400, "enter a name")
		return
	}
	c.Enabled = in.Enabled
	if in.Slots < 0 || in.Slots > 20 || in.Daily < 0 || in.Daily > 100 {
		writeErr(rw, 400, "Invalid IP limits")
		return
	}
	if id == 0 {
		c.Slots = 1
		c.Daily = 5
	}
	if in.Slots > 0 {
		c.Slots = in.Slots
	}
	if in.Daily > 0 {
		c.Daily = in.Daily
	}
	if len(c.IPs) > c.Slots && in.Slots > 0 {
		c.IPs = c.IPs[len(c.IPs)-c.Slots:]
	}
	if in.IPs != nil {
		writeErr(rw, 400, "IPs are read-only. Use a registration link.")
		return
	}
	if c.IPs == nil {
		c.IPs = []string{}
	}
	c.AllGroups = in.AllGroups || len(in.Groups) == 0
	c.Groups = []int64{}
	if !c.AllGroups {
		gs, _ := w.p.DB.Groups()
		ok := map[int64]bool{}
		for _, g := range gs {
			ok[g.ID] = true
		}
		for _, g := range in.Groups {
			if ok[g] {
				c.Groups = append(c.Groups, g)
			}
		}
	}
	if in.LimitGB < 0 || in.SpeedMbps < 0 {
		writeErr(rw, 400, "limits cannot be negative")
		return
	}
	c.LimitGB, c.SpeedMbps = in.LimitGB, in.SpeedMbps
	switch in.Reset {
	case "never", "month", "week", "day":
		c.Reset = in.Reset
	default:
		c.Reset = "month"
	}
	c.Expires = strings.TrimSpace(in.Expires)
	if c.Expires != "" {
		if _, err := time.Parse("2006-01-02", c.Expires); err != nil {
			writeErr(rw, 400, "the expiry date must look like 2027-03-01")
			return
		}
	}
	if err := w.p.DB.SaveClient(c); err != nil {
		writeErr(rw, 500, err.Error())
		return
	}
	w.p.Rebuild()
	ev := "Client changed"
	if id == 0 {
		ev = "Client added"
	}
	w.audit(r, "change", ev, c.Name, "saved")
	writeJSON(rw, w.clientView(c))
}

func (w *webServer) toggleClient(rw http.ResponseWriter, r *http.Request) {
	w.clientMu.Lock()
	defer w.clientMu.Unlock()
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(rw, 400, err.Error())
		return
	}
	c, err := w.p.DB.Client(pathID(r))
	if err != nil {
		writeErr(rw, 404, "no such client")
		return
	}
	c.Enabled = in.Enabled
	w.p.DB.SaveClient(c)
	w.p.Rebuild()
	state := "disabled"
	if in.Enabled {
		state = "enabled"
	}
	w.audit(r, "change", "Client changed", c.Name+": "+state, "saved")
	writeJSON(rw, w.clientView(c))
}

func (w *webServer) deleteClient(rw http.ResponseWriter, r *http.Request) {
	w.clientMu.Lock()
	defer w.clientMu.Unlock()
	c, err := w.p.DB.Client(pathID(r))
	if err != nil {
		writeErr(rw, 404, "no such client")
		return
	}
	w.p.DB.DeleteClient(c.ID)
	w.p.Rebuild()
	w.audit(r, "change", "Client deleted", c.Name, "saved")
	writeJSON(rw, map[string]bool{"ok": true})
}

func (w *webServer) resetClient(rw http.ResponseWriter, r *http.Request) {
	c, err := w.p.DB.Client(pathID(r))
	if err != nil {
		writeErr(rw, 404, "no such client")
		return
	}
	w.p.DB.ResetClientUsage(c.ID)
	w.p.Rebuild()
	w.audit(r, "change", "Client changed", c.Name+": usage reset", "saved")
	c, _ = w.p.DB.Client(c.ID)
	writeJSON(rw, w.clientView(c))
}
