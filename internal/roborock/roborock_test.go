package roborock

import (
	"net/url"
	"testing"

	"github.com/AlexxIT/go2rtc/pkg/roborock"
)

func TestFreshSource(t *testing.T) {
	old := "roborock://mqtt-eu.roborock.com:8883?u=user1&s=olds&k=oldk&did=dev1&key=key1&pin=1234"

	// no auth - keep source as is
	Auth.UserData = nil
	if got := freshSource(old); got != old {
		t.Fatalf("no auth: %s", got)
	}

	ui := &roborock.UserInfo{}
	ui.IoT.User, ui.IoT.Pass, ui.IoT.Domain = "user1", "news", "newk"
	Auth.UserData = ui

	u, err := url.Parse(freshSource(old))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if u.Host != "mqtt-eu.roborock.com:8883" || q.Get("u") != "user1" || q.Get("s") != "news" ||
		q.Get("k") != "newk" || q.Get("did") != "dev1" || q.Get("key") != "key1" || q.Get("pin") != "1234" {
		t.Fatalf("wrong fresh source: %s", u)
	}

	// other account - keep source as is
	other := "roborock://mqtt-eu.roborock.com:8883?u=user2&s=olds&k=oldk&did=dev1&key=key1&pin=1234"
	if got := freshSource(other); got != other {
		t.Fatalf("other account: %s", got)
	}

	// refresh hook is called before each dial
	Refresh = func() { ui.IoT.Pass = "s3" }
	if q = mustQuery(t, freshSource(old)); q.Get("s") != "s3" {
		t.Fatalf("refresh hook: %s", q.Get("s"))
	}
	Refresh = nil
}

func mustQuery(t *testing.T, s string) url.Values {
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return u.Query()
}
