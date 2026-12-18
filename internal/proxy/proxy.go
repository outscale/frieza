package proxy

import (
	"bytes"
	"crypto/tls"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/elazarl/goproxy"
	"github.com/outscale/frieza/internal/common"
)

type Options struct {
	Listen     string // e.g. "127.0.0.1:8888"
	Capture    string // capture name (= CI run id)
	Profile    *common.Profile
	Config     *common.Config
	CaCertPath string
	CaKeyPath  string
}

type matchedReq struct {
	r    *rule
	body []byte
}

func Serve(opts Options) error {
	handler, _, err := newHandler(opts)
	if err != nil {
		return err
	}
	log.Printf("frieza proxy listening on %s", opts.Listen)
	log.Printf("CA certificate: %s", opts.CaCertPath)
	log.Printf("trust the CA in your clients:")
	log.Printf("  HTTPS_PROXY=http://%s", opts.Listen)
	log.Printf("  SSL_CERT_FILE=%s", opts.CaCertPath)
	log.Printf("  NODE_EXTRA_CA_CERTS=%s", opts.CaCertPath)
	server := &http.Server{
		Addr:              opts.Listen,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return server.ListenAndServe()
}

func newHandler(opts Options) (http.Handler, *Capture, error) {
	ca, err := tls.LoadX509KeyPair(opts.CaCertPath, opts.CaKeyPath)
	if err != nil {
		return nil, nil, err
	}

	capture, err := NewCapture(opts.Capture, opts.Profile.Name, opts.Config)
	if err != nil {
		return nil, nil, err
	}

	enabled := make(map[string]bool)
	providers, err := opts.Profile.GetProviders()
	if err != nil {
		return nil, nil, err
	}
	for _, provider := range providers {
		enabled[provider] = true
	}

	caMitm := &goproxy.ConnectAction{Action: goproxy.ConnectMitm, TLSConfig: goproxy.TLSConfigFromCA(&ca)}
	var alwaysMitm goproxy.FuncHttpsHandler = func(host string, ctx *goproxy.ProxyCtx) (*goproxy.ConnectAction, string) {
		return caMitm, host
	}
	proxy := goproxy.NewProxyHttpServer()
	proxy.OnRequest().HandleConnect(alwaysMitm)

	proxy.OnRequest().DoFunc(func(req *http.Request, ctx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
		r := matchRule(req.Method, req.URL.Path)
		if r == nil {
			return req, nil
		}
		if !enabled[r.provider] {
			log.Printf("frieza proxy: ignoring %s: profile %q has no provider %q", r.op, opts.Profile.Name, r.provider)
			return req, nil
		}
		var body []byte
		if req.Body != nil {
			var err error
			if body, err = io.ReadAll(req.Body); err != nil {
				return req, nil
			}
			req.Body = io.NopCloser(bytes.NewReader(body))
		}
		ctx.UserData = &matchedReq{r: r, body: body}
		return req, nil
	})

	proxy.OnResponse().DoFunc(func(resp *http.Response, ctx *goproxy.ProxyCtx) *http.Response {
		matched, ok := ctx.UserData.(*matchedReq)
		if !ok {
			return resp
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return resp
		}
		resp.Body = io.NopCloser(bytes.NewReader(body))
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return resp
		}
		for _, it := range matched.r.extract(matched.body, body) {
			log.Printf("captured %s %s", it.typ, it.id)
			capture.Add(matched.r.provider, it.typ, it.id)
		}
		return resp
	})

	return proxy, capture, nil
}
