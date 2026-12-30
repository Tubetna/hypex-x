package dispatcher

import (
	"runtime"
	"sync"
	"testing"

	"github.com/xtls/xray-core/common/buf"
)

type countWriter struct {
	mu     sync.Mutex
	closed int
}

func (w *countWriter) WriteMultiBuffer(mb buf.MultiBuffer) error { return nil }
func (w *countWriter) Close() error {
	runtime.Gosched() // đóng kết nối thật mất thời gian, luồng khác chen vào ghi m.links
	w.mu.Lock()
	w.closed++
	w.mu.Unlock()
	return nil
}

type nopReader struct{}

func (nopReader) ReadMultiBuffer() (buf.MultiBuffer, error) { return nil, nil }

// Panel gỡ khách đúng lúc khách đang mở/đóng kết nối: bản cũ sập cả tiến trình.
func TestCloseAllWhileLinksChange(t *testing.T) {
	m := &LinkManager{links: make(map[*ManagedWriter]buf.Reader)}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 { // giữ sẵn nhiều kết nối để CloseAll duyệt lâu, dễ đụng
				ws := make([]*ManagedWriter, 500)
				for i := range ws {
					ws[i] = &ManagedWriter{writer: &countWriter{}, manager: m}
					m.AddLink(ws[i], nopReader{})
				}
				for _, w := range ws {
					m.RemoveWriter(w)
				}
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	for { // gọi suốt lúc khách còn mở kết nối
		select {
		case <-done:
			return
		default:
			m.CloseAll()
		}
	}
}

func TestCloseAllClosesEveryLink(t *testing.T) {
	m := &LinkManager{links: make(map[*ManagedWriter]buf.Reader)}
	w := &countWriter{}
	for range 100 {
		m.AddLink(&ManagedWriter{writer: w, manager: m}, nopReader{})
	}
	m.CloseAll()
	if w.closed != 100 || len(m.links) != 0 {
		t.Fatalf("đóng %d/100, còn %d", w.closed, len(m.links))
	}
}
