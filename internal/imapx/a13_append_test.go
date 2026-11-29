package imapx

// A13 Teil 4 (ADR-007 Nachtrag 2): Geschriebene Bytes zählen als Aktivität,
// und nach dem Literal eines APPEND gilt eine längere Antwortfrist. Ein
// geskripteter Server über net.Pipe in einer testing/synctest-Blase
// (künstliche Uhr): Gruß, „+“ auf den APPEND, dann langsames Lesen des
// Literals, Schweigen, Antwort. imapmemserver aus pipeServer nimmt sofort an
// und antwortet sofort und taugt dafür nicht.

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/provider"
)

// slowAppendServer spielt den Server: liest den Literal in Stücken von
// chunk Bytes mit pause dazwischen, schweigt danach quiet lang und
// antwortet dann mit OK und APPENDUID. Er schickt währenddessen kein Byte.
type slowAppendServer struct {
	chunk int
	pause time.Duration
	quiet time.Duration
	// literalDone: Zeitpunkt, zu dem der Literal ganz gelesen ist.
	literalDone time.Time
	// done ist zu, sobald serve endet (die Blase wartet darauf).
	done chan struct{}
}

func (s *slowAppendServer) serve(conn net.Conn) {
	defer close(s.done)
	defer conn.Close()
	br := bufio.NewReaderSize(conn, 1024)
	if _, err := io.WriteString(conn, "* OK [CAPABILITY IMAP4rev1 UIDPLUS] ready\r\n"); err != nil {
		return
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		tag, rest, _ := strings.Cut(strings.TrimRight(line, "\r\n"), " ")
		if !strings.HasPrefix(strings.ToUpper(rest), "APPEND ") {
			if _, err := fmt.Fprintf(conn, "%s OK done\r\n", tag); err != nil {
				return
			}
			continue
		}
		i := strings.LastIndexByte(rest, '{')
		n, err := strconv.Atoi(strings.TrimSuffix(rest[i+1:], "}"))
		if err != nil {
			return
		}
		if _, err := io.WriteString(conn, "+ go ahead\r\n"); err != nil {
			return
		}
		buf := make([]byte, s.chunk)
		for left := n; left > 0; {
			time.Sleep(s.pause)
			k, err := br.Read(buf[:min(len(buf), left)])
			if err != nil {
				return
			}
			left -= k
		}
		s.literalDone = time.Now()
		if _, err := br.ReadString('\n'); err != nil { // CRLF nach dem Literal
			return
		}
		time.Sleep(s.quiet)
		if _, err := fmt.Fprintf(conn, "%s OK [APPENDUID 7 42] APPEND completed\r\n", tag); err != nil {
			return
		}
	}
}

func slowAppendDial(t *testing.T, s *slowAppendServer, maxDur time.Duration) *Client {
	t.Helper()
	s.done = make(chan struct{})
	cfg := Config{Host: "127.0.0.1", Port: 143, TLS: TLSNone, InsecureTestServer: true, CommandTimeout: 30 * time.Second,
		CommandMaxDuration: maxDur,
		dialContext: func(context.Context, string, string) (net.Conn, error) {
			cli, srv := net.Pipe()
			go s.serve(srv)
			return cli, nil
		}}
	c, err := Dial(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestA13AppendResponseTimeout(t *testing.T) {
	for _, c := range []struct {
		size int64
		want time.Duration
	}{{1 << 10, 30 * time.Second}, {1<<20 - 1, 30 * time.Second}, {15 << 20, 180 * time.Second}, {15<<20 + 600<<10, 180 * time.Second},
		{16 << 20, 190 * time.Second}} {
		if got := appendResponseTimeout(30*time.Second, c.size); got != c.want {
			t.Errorf("size %d: %s, want %s", c.size, got, c.want)
		}
	}
	// Eine größere Schweigefrist bleibt.
	if got := appendResponseTimeout(5*time.Minute, 16<<20); got != 5*time.Minute {
		t.Errorf("larger command_timeout: %s", got)
	}
}

func TestA13AppendWatchdogSynctest(t *testing.T) {
	big := make([]byte, 16<<20)
	// 16 MiB, gelesen mit 256 KiB/s (64 KiB alle 250 ms): 64 s ohne ein
	// Byte vom Server; danach 150 s Schweigen bis zur Antwort.
	t.Run("slow upload and slow answer", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := &slowAppendServer{chunk: 64 << 10, pause: 250 * time.Millisecond, quiet: 150 * time.Second}
			c := slowAppendDial(t, s, 10*time.Minute)
			defer func() { c.Close(); <-s.done }()
			start := time.Now()
			res, err := c.AppendInfo("Drafts", big, nil, time.Time{})
			if err != nil {
				t.Fatalf("append: %v", err)
			}
			if res.UID != 42 || res.UIDValidity != 7 {
				t.Fatalf("result = %+v", res)
			}
			if up := s.literalDone.Sub(start); up < 60*time.Second {
				t.Fatalf("upload took %s, want at least 60s", up)
			}
		})
	})
	// Schweigt der Server nach dem Literal länger als die Frist (190 s),
	// schließt der Watchdog exakt nach der Frist, und die Meldung nennt sie.
	t.Run("answer too late", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := &slowAppendServer{chunk: 64 << 10, pause: 250 * time.Millisecond, quiet: 200 * time.Second}
			c := slowAppendDial(t, s, 10*time.Minute)
			defer func() { c.Close(); <-s.done }()
			_, err := c.AppendInfo("Drafts", big, nil, time.Time{})
			if !errors.Is(err, provider.ErrConnection) || !errors.Is(err, provider.ErrTimeout) ||
				!strings.Contains(err.Error(), "provider: connection failed: server did not answer within 3m10s (watchdog closed the connection)") {
				t.Fatalf("err = %v", err)
			}
			if d := time.Since(s.literalDone); d != 190*time.Second {
				t.Fatalf("watchdog fired %s after the literal, want exactly 190s", d)
			}
		})
	})
	// Ein Literal von 1 KB: Frist = command_timeout wie bisher.
	t.Run("small literal keeps command_timeout", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := &slowAppendServer{chunk: 1 << 10, quiet: 31 * time.Second}
			c := slowAppendDial(t, s, 10*time.Minute)
			defer func() { c.Close(); <-s.done }()
			_, err := c.AppendInfo("Drafts", make([]byte, 1<<10), nil, time.Time{})
			if !errors.Is(err, provider.ErrConnection) || !strings.Contains(err.Error(), "did not answer within 30s") {
				t.Fatalf("err = %v", err)
			}
			if d := time.Since(s.literalDone); d != 30*time.Second {
				t.Fatalf("watchdog fired %s after the literal, want exactly 30s", d)
			}
		})
	})
	// Die Obergrenze greift weiter: 2 min insgesamt.
	t.Run("total limit", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := &slowAppendServer{chunk: 64 << 10, pause: 250 * time.Millisecond, quiet: 150 * time.Second}
			c := slowAppendDial(t, s, 2*time.Minute)
			defer func() { c.Close(); <-s.done }()
			start := time.Now()
			_, err := c.AppendInfo("Drafts", big, nil, time.Time{})
			if !errors.Is(err, provider.ErrConnection) || !strings.Contains(err.Error(), "did not finish within 2m0s") {
				t.Fatalf("err = %v", err)
			}
			if d := time.Since(start); d != 2*time.Minute {
				t.Fatalf("watchdog fired after %s, want exactly 2m", d)
			}
		})
	})
	// Nach dem APPEND gilt für das nächste Kommando wieder command_timeout.
	t.Run("next command back to command_timeout", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s := &slowAppendServer{chunk: 64 << 10, pause: 10 * time.Millisecond, quiet: time.Second}
			c := slowAppendDial(t, s, 10*time.Minute)
			defer func() { c.Close(); <-s.done }()
			if _, err := c.AppendInfo("Drafts", make([]byte, 2<<20), nil, time.Time{}); err != nil {
				t.Fatal(err)
			}
			if got := c.silence(); got != 50*time.Second {
				t.Fatalf("after the append: %s", got)
			}
			if err := c.run(func() error { return nil }); err != nil {
				t.Fatal(err)
			}
			if got := c.silence(); got != 30*time.Second {
				t.Fatalf("next command: %s", got)
			}
		})
	})
}

// A13 Teil 4 (a): Write gibt große Puffer in Stücken von höchstens 64 KiB
// weiter und führt den Zeitpunkt je Stück nach.
func TestA13ActivityConnWriteChunks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cli, srv := net.Pipe()
		a := &activityConn{Conn: cli}
		var sizes []int
		var stamps []time.Time
		done := make(chan struct{})
		go func() {
			defer close(done)
			buf := make([]byte, 1<<20)
			for {
				time.Sleep(time.Second)
				n, err := srv.Read(buf)
				if err != nil {
					return
				}
				sizes = append(sizes, n)
				stamps = append(stamps, time.Now())
			}
		}()
		n, err := a.Write(make([]byte, 3*writeChunk+10))
		if err != nil || n != 3*writeChunk+10 {
			t.Fatalf("write: %d %v", n, err)
		}
		if got := a.lastActive(); !got.Equal(time.Now()) {
			t.Fatalf("last activity %s, now %s", got, time.Now())
		}
		_ = cli.Close()
		<-done
		if len(sizes) != 4 || sizes[0] != writeChunk || sizes[3] != 10 {
			t.Fatalf("chunks = %v", sizes)
		}
	})
}
