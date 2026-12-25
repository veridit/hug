//go:build !windows

package team

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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
		// What hug read, so a miss shows its cause: the rows of both runs and
		// their children in the process list now.
		ps, _ := r.c.procs()
		var rows []string
		for _, pr := range ps {
			if pr.Pid == a.run || pr.Pid == b.run || pr.Ppid == a.run || pr.Ppid == b.run {
				rows = append(rows, fmt.Sprintf("%d<%d %q", pr.Pid, pr.Ppid, pr.Args))
			}
		}
		t.Fatalf("liveMembers = %q, want ant,bee; ant run %d, bee run %d, rows: %s", got, a.run, b.run, strings.Join(rows, "; "))
	}
	if !r.liveFile("ant") || !r.liveFile("bee") {
		t.Fatalf("a real member's live file was removed")
	}
}

// k2kvm6 AMEND: a run that starts while hug team ls reads the process list,
// under a name whose old file was stale, has a pid that list did not show. Its
// file must survive, with the new pid. Procs is the hook: it rewrites the file
// (a new run under that name) while it "runs ps".
func TestAFileRewrittenWhileTheProcessListIsReadSurvives(t *testing.T) {
	r := newStopRig(t)
	r.live("fox", 999999, "") // the old run: its pid is not in the list
	newPid := os.Getpid()
	r.c.Procs = func() ([]Proc, error) {
		r.live("fox", newPid, "") // the new run starts and writes its file now
		return []Proc{{Pid: 1, Ppid: 0, Args: []string{"/sbin/launchd"}}}, nil
	}
	if got := r.c.liveMembers(); len(got) != 0 {
		t.Fatalf("liveMembers = %v; the new run's pid is not in the list it read, so it is not judged live now", got)
	}
	b, err := os.ReadFile(filepath.Join(r.c.liveDir(), "fox.json"))
	if err != nil {
		t.Fatalf("the live file of the run that started during the listing was removed: %v", err)
	}
	if !strings.Contains(string(b), strconv.Itoa(newPid)) {
		t.Fatalf("live file = %s; want the new run's pid %d", b, newPid)
	}
}

// k2kvm6: a pid that is another member's hug team run (a name the file does
// not carry) is not this member's.
func TestAnotherMembersRunIsNotThisOne(t *testing.T) {
	r := newStopRig(t)
	r.c.Procs = procsOf(map[int]string{os.Getpid(): "/opt/bin/hug team run engineer --name bee"})
	r.live("fox", os.Getpid(), "")
	if got := r.c.liveMembers(); len(got) != 0 || r.liveFile("fox") {
		t.Fatalf("liveMembers = %v, fox's file present %v; pid %d is bee's run", got, r.liveFile("fox"), os.Getpid())
	}
}
