//go:build !windows

package team

import (
	"os"
	"strings"
	"testing"
)

// procsOf is a fixed process list: pid -> its command line.
func procsOf(m map[int]string) func() ([]Proc, error) {
	return func() ([]Proc, error) {
		var ps []Proc
		for pid, cmd := range m {
			ps = append(ps, Proc{Pid: pid, Ppid: 1, Args: strings.Fields(cmd)})
		}
		return ps, nil
	}
}

// k2kvm6 check 1: griffin's run is gone and its pid is now another process
// (alive: this test's parent, which the injected list calls a commerce
// daemon); fox's pid is its hug team run. Every reader of the live files
// leaves griffin out and removes its file; fox stays.
func TestAReusedPidIsNotAMemberAndItsFileGoes(t *testing.T) {
	for _, reader := range []string{"ls", "liveMembers", "stop-list"} {
		t.Run(reader, func(t *testing.T) {
			r := newStopRig(t)
			reused := os.Getppid()
			r.c.Procs = procsOf(map[int]string{
				os.Getpid(): "/opt/bin/hug team run engineer --name fox",
				reused:      "/System/Library/PrivateFrameworks/commerce.framework/commercekitd",
			})
			r.live("fox", os.Getpid(), "")
			r.live("griffin", reused, "")
			var got string
			switch reader {
			case "ls":
				if err := r.c.Ls(); err != nil {
					t.Fatal(err)
				}
				got = r.out.String()
			case "liveMembers":
				for _, l := range r.c.liveMembers() {
					got += l.Name + " "
				}
			case "stop-list":
				err := r.c.Stop("")
				if err == nil {
					t.Fatal("Stop with no name succeeded")
				}
				got = err.Error()
			}
			if strings.Contains(got, "griffin") || !strings.Contains(got, "fox") {
				t.Errorf("%s says %q; want fox and not griffin (its pid is another process)", reader, got)
			}
			if r.liveFile("griffin") {
				t.Errorf("%s left griffin's stale live file", reader)
			}
			if !r.liveFile("fox") {
				t.Errorf("%s removed fox's live file", reader)
			}
		})
	}
}

// k2kvm6 check 2: a member's run still counts while its pig has ended (a
// member at its context limit: the run waits in its pane), and a pig that
// runs does not change that. Real processes, the real process list.
func TestARealMembersRunIsListedAlsoWhenItsPigEnded(t *testing.T) {
	r := newStopRig(t)
	a := startMemberWith(t, r.dir, "ant", true)
	b := startMember(t, r.dir, "bee")
	r.live("ant", a.run, "")
	r.live("bee", b.run, "")
	var names []string
	for _, l := range r.c.liveMembers() {
		names = append(names, l.Name)
	}
	if got := strings.Join(names, ","); got != "ant,bee" {
		t.Fatalf("liveMembers = %q, want ant,bee", got)
	}
	if !r.liveFile("ant") || !r.liveFile("bee") {
		t.Fatalf("a real member's live file was removed")
	}
}
