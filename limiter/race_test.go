package limiter

import (
	"sync"
	"testing"

	"github.com/InazumaV/V2bX/api/panel"
)

// Panel gỡ khách đúng lúc khách khác đang mở kết nối: bản cũ sập cả tiến trình.
func TestUpdateUserWhileCheckingDeviceLimit(t *testing.T) {
	const n = 2000
	alive := &panel.AliveMap{Alive: map[int]int{}, IPs: map[int][]string{}}
	users := make([]panel.UserInfo, n)
	for i := range users {
		users[i] = panel.UserInfo{Id: i, Uuid: "u"}
		alive.Alive[i] = 5
		alive.IPs[i] = []string{"1.2.3.4"}
	}
	l := &Limiter{UserLimitInfo: new(sync.Map), UserOnlineIP: new(sync.Map), SpeedLimiter: new(sync.Map), UUIDtoUID: map[string]int{}}
	l.SetAlive(alive)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
					l.overDeviceLimit(i%n, 1, "9.9.9.9")
				}
			}
		}()
	}
	for range 200 {
		l.UpdateUser("tag", nil, users)
		l.SetAlive(&panel.AliveMap{Alive: map[int]int{1: 5}, IPs: alive.IPs})
	}
	close(stop)
	wg.Wait()
}
