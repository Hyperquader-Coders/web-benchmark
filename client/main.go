// client: -load L -n N -c C [-ca PEM] [-new] [-check] [-mem FILE] [-mhz CPUS] BASE. A closed-loop load
// against one server: C senders, each sending its next request once the last is answered, N in
// all, on kept-alive connections, or with -new a new connection a request (over HTTPS a full
// handshake each: no session resumption), never more than C connections at once. -ca names the
// certificate an https BASE is trusted by. Every answer not 200, cut short, or not given counts
// as bad; with -check an answer whose body is not the one its request asked for counts as bad
// too. With -why each bad answer is printed on standard error (when, the kind, the connection's
// local address, its request number on it, the bytes read), and the connections used at the
// end. It prints one line:
//
//	<requests>/s p50 <ms> p90 <ms> p99 <ms> bad <n> mb/s <MB a second>
//
// With -probe PATH, a probe as a kubelet's runs beside the load, from its start to its end: GET
// PATH every -every, each on a new connection, failed when it is not 200 within -probe-timeout.
// The line then ends with
//
//	probe <n> p50 <ms> p99 <ms> max <ms> fail <n>
//
// With -mem FILE, a cgroup's memory.stat, the most its anon and sock held together while the
// load ran, read every 20 ms, ends the line: mem_peak <bytes>.
//
// With -mhz CPUS, a list of cpus as 0,2,4,6, the mean of their scaling_cur_freq, read every 50 ms
// while the load ran, ends the line: mhz <MHz>.
//
// With -wait D it sends no load: it asks GET BASE/ until the answer is 200, for D at most, and
// exits 0 once answered, 1 if never; -wait 0s asks once.
//
// The loads:
//
//	hello     GET /w; with -check GET /w/<k>, its body checked to begin "hello /w/<k> from "
//	up        GET /, the app servers' "up"
//	read      GET /notes/{id}, a random note of 10,000
//	session   GET /app/notes/{id} with the cookie s=s<k>, a random session of 1,000
//	write     POST /notes/{id}/hit
//	download  GET /file, read whole
//	upload    PUT /file, -size random bytes (a fixed seed), with its Content-Length
//	cpu       GET /cpu, the app servers' CPU-bound work
//	slow      GET /slow, the app servers' call to a slow upstream
//	echo      POST /echo, -size bytes from a random place in a random buffer, answered with
//	          the same bytes; with -check compared byte for byte
//	ws        a WebSocket to /ws a sender, kept open: N binary messages of -size bytes from a
//	          random place in a random buffer, each echoed; with -check compared byte for byte.
//	          A socket that fails is counted bad and opened again
//
// Over HTTPS the client offers its key exchange groups in the order Go had up to 1.27.4, X25519
// before P-256, P-384 and P-521 (tlsdemote256ecc=0 below). Go 1.27.5 and later put P-384 first,
// and a server that takes the client's first group it knows, as GnuTLS does, then makes a P-384
// exchange, at about twice the CPU of X25519: a new connection's figure would follow Go's release,
// not the server measured.
//
//go:debug tlsdemote256ecc=0
package main

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptrace"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// probeRun is the probe's result: each answered probe's time, and the probes that failed.
type probeRun struct {
	lat  []time.Duration
	fail int
}

// probe sends GET url every `every`, each on a new connection with `timeout`, until stop closes.
func probe(url string, every, timeout time.Duration, tlsc *tls.Config, stop <-chan struct{}) probeRun {
	cl := &http.Client{Timeout: timeout, Transport: &http.Transport{DisableKeepAlives: true,
		TLSClientConfig: tlsc, TLSNextProto: map[string]func(string, *tls.Conn) http.RoundTripper{}}}
	var run probeRun
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			return run
		case <-tick.C:
		}
		t := time.Now()
		resp, err := cl.Get(url)
		if err != nil {
			run.fail++
			continue
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			run.fail++
			continue
		}
		run.lat = append(run.lat, time.Since(t))
	}
}

// held is what a cgroup's memory.stat gives as anon and sock together, in bytes; 0 when it
// cannot be read.
func held(path string) int64 {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	var sum int64
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), " ")
		if ok && (k == "anon" || k == "sock") {
			n, _ := strconv.ParseInt(v, 10, 64)
			sum += n
		}
	}
	return sum
}

// peak reads held(path) every 20 ms until stop closes, and gives the most it read.
func peak(path string, stop <-chan struct{}) int64 {
	most := held(path)
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			return most
		case <-tick.C:
			most = max(most, held(path))
		}
	}
}

// meanMHz reads each cpu's scaling_cur_freq at once, every 50 ms and when stop closes, and gives
// the mean of every reading in MHz; 0 when none could be read.
func meanMHz(cpus []string, stop <-chan struct{}) int64 {
	var sum, count int64
	read := func() {
		for _, c := range cpus {
			b, err := os.ReadFile("/sys/devices/system/cpu/cpu" + c + "/cpufreq/scaling_cur_freq")
			if err != nil {
				continue
			}
			khz, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
			if err == nil {
				sum += khz / 1000
				count++
			}
		}
	}
	read()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			read()
			if count == 0 {
				return 0
			}
			return sum / count
		case <-tick.C:
			read()
		}
	}
}

// ready asks GET base/ until it answers 200, for `within` at most; once when within is 0.
func ready(cl *http.Client, base string, within time.Duration) bool {
	end := time.Now().Add(within)
	for {
		resp, err := cl.Get(base + "/")
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return true
			}
		}
		if !time.Now().Before(end) {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// ms is the q quantile of the sorted lat, in milliseconds; 0 for none.
func ms(lat []time.Duration, q float64) float64 {
	if len(lat) == 0 {
		return 0
	}
	return float64(lat[int(q*float64(len(lat)-1))].Microseconds()) / 1000
}

func main() {
	n := flag.Int("n", 30000, "requests")
	c := flag.Int("c", 16, "in flight")
	load := flag.String("load", "hello", "hello, up, read, session, write, download, upload, cpu, slow, echo or ws")
	size := flag.Int("size", 64<<20, "an upload's, an echo's or a WebSocket message's bytes")
	ca := flag.String("ca", "", "the PEM certificate an https BASE is trusted by")
	fresh := flag.Bool("new", false, "a new connection a request")
	check := flag.Bool("check", false, "an answer whose body is not its request's counts as bad")
	probePath := flag.String("probe", "", "a path probed beside the load, as a kubelet probes")
	every := flag.Duration("every", 100*time.Millisecond, "the time between probes")
	probeTimeout := flag.Duration("probe-timeout", time.Second, "a probe not answered within it fails")
	memStat := flag.String("mem", "", "a cgroup's memory.stat, whose peak anon and sock end the line")
	mhzCPUs := flag.String("mhz", "", "cpus, as 0,2,4,6, whose mean frequency ends the line")
	wait := flag.Duration("wait", -1, "no load: wait up to this long for GET BASE/ to answer 200")
	why := flag.Bool("why", false, "each bad answer on standard error: what it was and when")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: client [-load L] [-n N] [-c C] [-size BYTES] [-ca PEM] [-new] [-check] [-probe PATH] [-mem FILE] [-mhz CPUS] [-wait D] BASE")
		os.Exit(2)
	}
	base := flag.Arg(0)
	// HTTP/1.1 only, over TLS too (an empty TLSNextProto): Go's server would otherwise answer in
	// HTTP/2, which the others do not speak.
	// MaxConnsPerHost: without it a request waiting on a dial takes a connection freed meanwhile and
	// the dialled one joins the pool, so C senders hold more than C connections; past a server's
	// limit per address (odin-web's 256) the extra one is refused 503.
	tr := &http.Transport{MaxIdleConnsPerHost: *c, MaxConnsPerHost: *c, DisableCompression: true,
		DisableKeepAlives: *fresh, TLSNextProto: map[string]func(string, *tls.Conn) http.RoundTripper{}}
	if *ca != "" {
		pem, err := os.ReadFile(*ca)
		if err != nil {
			fmt.Fprintln(os.Stderr, "client:", err)
			os.Exit(1)
		}
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM(pem)
		tr.TLSClientConfig = &tls.Config{RootCAs: pool}
	}
	cl := &http.Client{Transport: tr}
	if *wait >= 0 {
		cl.Timeout = time.Second
		if !ready(cl, base, *wait) {
			os.Exit(1)
		}
		return
	}
	// upload sends the payload whole; echo and ws send -size bytes from a random place in it, so
	// an answer meant for another request does not match.
	payloadSize := *size
	if *load == "echo" || *load == "ws" {
		payloadSize = *size + 1<<20
	}
	payload := make([]byte, payloadSize)
	rand.New(rand.NewSource(1)).Read(payload)

	jobs := make(chan int)
	var mu sync.Mutex
	var lat []time.Duration
	bad := 0
	var moved int64
	served := map[string]int{} // requests sent on each connection, by its local address
	var wg sync.WaitGroup
	stop := make(chan struct{})
	probed := make(chan probeRun, 1)
	if *probePath != "" {
		go func() { probed <- probe(base+*probePath, *every, *probeTimeout, tr.TLSClientConfig, stop) }()
	}
	peaked := make(chan int64, 1)
	if *memStat != "" {
		go func() { peaked <- peak(*memStat, stop) }()
	}
	freq := make(chan int64, 1)
	if *mhzCPUs != "" {
		go func() { freq <- meanMHz(strings.Split(*mhzCPUs, ","), stop) }()
	}
	// failed counts one bad answer, and says what it was with -why.
	start := time.Now()
	failed := func(format string, args ...any) {
		mu.Lock()
		bad++
		mu.Unlock()
		if *why {
			fmt.Fprintf(os.Stderr, "bad at %.3fs: %s\n", time.Since(start).Seconds(), fmt.Sprintf(format, args...))
		}
	}
	for range *c {
		wg.Add(1)
		if *load == "ws" {
			go func() {
				defer wg.Done()
				r := rand.New(rand.NewSource(time.Now().UnixNano()))
				var ws *wsConn
				buf := make([]byte, 0, *size)
				for range jobs {
					if ws == nil {
						var err error
						if ws, err = wsDial(base, "/ws", tr.TLSClientConfig); err != nil {
							failed("websocket open: %v", err)
							continue
						}
					}
					off := r.Intn(len(payload) - *size)
					msg := payload[off : off+*size]
					t := time.Now()
					err := ws.send(msg)
					var got []byte
					if err == nil {
						got, err = ws.receive(buf)
					}
					d := time.Since(t)
					if err != nil {
						failed("websocket message: %v", err)
						ws.conn.Close()
						ws = nil
						continue
					}
					if *check && !bytes.Equal(got, msg) {
						failed("websocket message: %d bytes back, not the %d sent", len(got), len(msg))
						continue
					}
					mu.Lock()
					lat = append(lat, d)
					moved += int64(len(msg))
					mu.Unlock()
				}
				if ws != nil {
					ws.close()
				}
			}()
			continue
		}
		go func() {
			defer wg.Done()
			r := rand.New(rand.NewSource(time.Now().UnixNano()))
			for range jobs {
				id := r.Intn(10000) + 1
				var req *http.Request
				var want []byte   // the whole body asked for, with -check
				var prefix string // the body's start asked for, with -check
				switch *load {
				case "read":
					req, _ = http.NewRequest("GET", fmt.Sprintf("%s/notes/%d", base, id), nil)
				case "session":
					req, _ = http.NewRequest("GET", fmt.Sprintf("%s/app/notes/%d", base, id), nil)
					req.Header.Set("Cookie", fmt.Sprintf("s=s%d", r.Intn(1000)+1))
				case "write":
					req, _ = http.NewRequest("POST", fmt.Sprintf("%s/notes/%d/hit", base, id), nil)
				case "up":
					req, _ = http.NewRequest("GET", base+"/", nil)
				case "download":
					req, _ = http.NewRequest("GET", base+"/file", nil)
				case "upload":
					req, _ = http.NewRequest("PUT", base+"/file", bytes.NewReader(payload))
					req.ContentLength = int64(len(payload))
				case "cpu":
					req, _ = http.NewRequest("GET", base+"/cpu", nil)
				case "slow":
					req, _ = http.NewRequest("GET", base+"/slow", nil)
				case "echo":
					off := r.Intn(len(payload) - *size)
					want = payload[off : off+*size]
					req, _ = http.NewRequest("POST", base+"/echo", bytes.NewReader(want))
					req.ContentLength = int64(len(want))
					req.Header.Set("Content-Type", "application/octet-stream")
				default:
					if *check {
						k := r.Intn(1000000)
						prefix = fmt.Sprintf("hello /w/%d from ", k)
						req, _ = http.NewRequest("GET", fmt.Sprintf("%s/w/%d", base, k), nil)
					} else {
						req, _ = http.NewRequest("GET", base+"/w", nil)
					}
				}
				var conn string
				var reused bool
				nth := 0
				if *why {
					req = req.WithContext(httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{
						GotConn: func(i httptrace.GotConnInfo) {
							conn, reused = i.Conn.LocalAddr().String(), i.Reused
							mu.Lock()
							served[conn]++
							nth = served[conn]
							mu.Unlock()
						}}))
				}
				t := time.Now()
				resp, err := cl.Do(req)
				if err != nil {
					failed("error, conn %s request %d reused %v: %v", conn, nth, reused, err)
					continue
				}
				var body []byte
				var got int64
				var rerr error
				if *check && (want != nil || prefix != "") {
					body, rerr = io.ReadAll(resp.Body)
					got = int64(len(body))
				} else {
					got, rerr = io.Copy(io.Discard, resp.Body)
				}
				resp.Body.Close()
				d := time.Since(t)
				if resp.StatusCode != 200 || rerr != nil {
					failed("status %d, conn %s request %d reused %v, body %d bytes, read %v, Connection %q",
						resp.StatusCode, conn, nth, reused, got, rerr, resp.Header.Get("Connection"))
					continue
				}
				if want != nil && *check && !bytes.Equal(body, want) {
					failed("echo: %d bytes back, not the %d sent, conn %s request %d", len(body), len(want), conn, nth)
					continue
				}
				if prefix != "" && !bytes.HasPrefix(body, []byte(prefix)) {
					failed("hello: %q back for %q, conn %s request %d", body, prefix, conn, nth)
					continue
				}
				mu.Lock()
				lat = append(lat, d)
				switch *load {
				case "download":
					moved += got
				case "upload":
					moved += int64(len(payload))
				case "echo":
					moved += 2 * int64(len(want))
				}
				mu.Unlock()
			}
		}()
	}
	for i := range *n {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	el := time.Since(start)
	close(stop)
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	fmt.Printf("%.0f/s p50 %.2f p90 %.2f p99 %.2f bad %d mb/s %.1f",
		float64(*n)/el.Seconds(), ms(lat, 0.5), ms(lat, 0.9), ms(lat, 0.99), bad, float64(moved)/el.Seconds()/1e6)
	if *probePath != "" {
		pr := <-probed
		sort.Slice(pr.lat, func(i, j int) bool { return pr.lat[i] < pr.lat[j] })
		fmt.Printf(" probe %d p50 %.2f p99 %.2f max %.2f fail %d",
			len(pr.lat)+pr.fail, ms(pr.lat, 0.5), ms(pr.lat, 0.99), ms(pr.lat, 1), pr.fail)
	}
	if *memStat != "" {
		fmt.Printf(" mem_peak %d", <-peaked)
	}
	if *mhzCPUs != "" {
		fmt.Printf(" mhz %d", <-freq)
	}
	fmt.Println()
	if *why {
		fmt.Fprintf(os.Stderr, "connections %d\n", len(served))
	}
}
