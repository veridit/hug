//go:build darwin
package tui
import ("testing";"sync";"os/exec";"io";"fmt";"sync/atomic";"time")
func TestZZPty(t *testing.T){
 var mu sync.Mutex; errs:=map[string]int{}; var lost int64
 diag = func(f string,a ...any){ mu.Lock(); errs[fmt.Sprintf(f,a...)]++; mu.Unlock() }
 start:=time.Now()
 var wg sync.WaitGroup
 for g:=0;g<16;g++{wg.Add(1);go func(){defer wg.Done();for i:=0;i<400;i++{
  last,_:=runCapturingStderr(exec.Command("sh","-c","echo boom >&2; exit 1"),io.Discard); if last!="boom"{atomic.AddInt64(&lost,1)}
 }}()}
 wg.Wait(); t.Logf("PROBE runs 6400 in %s lost %d: %v",time.Since(start),lost,errs)
}
