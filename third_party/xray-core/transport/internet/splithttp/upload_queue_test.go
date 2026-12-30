package splithttp

import (
	"bytes"
	"io"
	"sync"
	"testing"
	"time"
)

// Khách gửi POST mà không mở GET: không ai đọc hàng chờ. Close phải thoát ngay
// và thả hết các Push đang chờ (bản cũ kẹt vĩnh viễn).
func TestUploadQueueCloseReleasesBlockedPush(t *testing.T) {
	q := NewUploadQueue(30)
	var wg sync.WaitGroup
	for i := range 60 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q.Push(Packet{Payload: make([]byte, 1024), Seq: uint64(i)})
		}()
	}
	time.Sleep(100 * time.Millisecond)
	done := make(chan struct{})
	go func() {
		q.Close()
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Close hoặc Push còn kẹt")
	}
	if err := q.Push(Packet{}); err == nil {
		t.Fatal("Push sau Close phải báo lỗi")
	}
}

// Gói tới lộn thứ tự, đọc bằng bộ đệm nhỏ: dữ liệu ra phải đúng nguyên vẹn.
func TestUploadQueueReordersConcurrentPackets(t *testing.T) {
	const packets, size = 500, 3000
	q := NewUploadQueue(30)
	var want []byte
	parts := make([][]byte, packets)
	for i := range parts {
		parts[i] = bytes.Repeat([]byte{byte(i), byte(i >> 8), byte(i * 7)}, size/3)
		want = append(want, parts[i]...)
	}
	next := make(chan int)
	go func() {
		for i := 0; i < packets; i += 4 { // từng cụm 4 gói, đảo ngược
			for j := min(i+3, packets-1); j >= i; j-- {
				next <- j
			}
		}
		close(next)
	}()
	for range 4 {
		go func() {
			for i := range next {
				if err := q.Push(Packet{Payload: parts[i], Seq: uint64(i)}); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	got := make([]byte, len(want))
	if _, err := io.ReadFull(q, got); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("dữ liệu sai thứ tự")
	}
	q.Close()
	if _, err := q.Read(got[:1]); err != io.EOF {
		t.Fatalf("Read sau Close = %v, cần EOF", err)
	}
}
