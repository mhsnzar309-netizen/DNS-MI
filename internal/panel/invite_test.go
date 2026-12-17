package panel

import (
	"context"
	"encoding/json"
	"github.com/mhsnzar309-netizen/DNS-MI/internal/config"
	"github.com/mhsnzar309-netizen/DNS-MI/internal/dnssrv"
	"github.com/mhsnzar309-netizen/DNS-MI/internal/geo"
	"github.com/mhsnzar309-netizen/DNS-MI/internal/logs"
	"github.com/mhsnzar309-netizen/DNS-MI/internal/store"
	"github.com/miekg/dns"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRegistration(t *testing.T) {
	p, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	os.WriteFile(p.Dir+"/geosite.dat", []byte("\x0a\x04\x0a\x02us"), 0600)
	os.WriteFile(p.Dir+"/version.txt", []byte("zzz"), 0600)
	p.Geo, err = geo.Open(p.Dir, false)
	if err != nil {
		t.Fatal(err)
	}
	p.Logs = logs.New(p.DB, 100, p.Log)
	p.DNS = dnssrv.New(p.Log, p.Logs, p.Country, mapper{p}, p.Cert)
	p.usage = newUsageTracker(p)
	p.nodes = newNodeManager(p)
	g := config.DefaultGeneral()
	g.Whitelist = true
	p.DB.PutJSON(config.KeyGeneral, g)
	w := newWebServer(p)
	manual := httptest.NewRecorder()
	w.saveClient(manual, httptest.NewRequest("POST", "/", strings.NewReader(`{"name":"manual","ips":["1.1.1.1"]}`)))
	if manual.Code != 400 {
		t.Fatal(manual.Code)
	}
	c := &store.Client{Name: "test", Slots: 2, Daily: 3, Enabled: true, Expires: time.Now().Format("2006-01-02")}
	if err = p.DB.SaveClient(c); err != nil {
		t.Fatal(err)
	}
	issue := func() string {
		r := httptest.NewRequest("POST", "/", nil)
		r.SetPathValue("id", "1")
		res := httptest.NewRecorder()
		w.issueInvite(res, r)
		var data map[string]string
		json.Unmarshal(res.Body.Bytes(), &data)
		if data["token"] == "" {
			t.Fatal(res.Body)
		}
		return data["token"]
	}
	token := issue()
	call := func(peer, ip string, code int) {
		body, _ := json.Marshal(map[string]string{"token": token, "ip": ip})
		r := httptest.NewRequest("POST", "/register", strings.NewReader(string(body)))
		r.RemoteAddr = peer + ":80"
		r.Header.Set("X-Forwarded-For", "8.8.8.8")
		res := httptest.NewRecorder()
		w.registerIP(res, r)
		if res.Code != code {
			t.Fatalf("expected %d, got %d %s", code, res.Code, res.Body)
		}
	}
	call("192.0.2.1", "", 200)
	call("192.0.2.1", "8.8.8.8", 409)
	call("192.0.2.1", "192.0.2.1", 200)
	name := "0123456789abcdef0123456789abcdef.dns-ui-check.example.com"
	q := new(dns.Msg)
	q.SetQuestion(name+".", dns.TypeA)
	p.DNS.Answer(context.Background(), q, netip.MustParseAddr("192.0.2.1"), "udp")
	req := httptest.NewRequest("POST", "/register", strings.NewReader(`{"token":"`+token+`","probe":"`+name+`"}`))
	req.RemoteAddr = "192.0.2.1:80"
	probe := httptest.NewRecorder()
	w.registerIP(probe, req)
	if !strings.Contains(probe.Body.String(), `"seen":true`) {
		t.Fatal(probe.Body)
	}
	w = newWebServer(p)
	call("192.0.2.2", "192.0.2.2", 200)
	call("192.0.2.2", "192.0.2.2", 200)
	call("192.0.2.3", "192.0.2.3", 200)
	if _, ok := p.DNS.Policy().Client(netip.MustParseAddr("192.0.2.1")); ok {
		t.Fatal("old IP retained")
	}
	if _, ok := p.DNS.Policy().Client(netip.MustParseAddr("192.0.2.2")); !ok {
		t.Fatal("second IP lost")
	}
	call("192.0.2.4", "192.0.2.4", 429)
	next := issue()
	call("192.0.2.4", "", 410)
	token = next
	p.DB.W.Exec("UPDATE clients SET expires='2000-01-01'")
	call("192.0.2.4", "", 403)
}
