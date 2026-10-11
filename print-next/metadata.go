package printnext

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/net/html"
)

var ErrUnsafeLink = errors.New("destination is not public")

const metadataLimit = 512 << 10
const metadataTimeout = 5 * time.Second

type Metadata struct {
	Lookup func(context.Context, string) ([]net.IPAddr, error)
	Dial   func(context.Context, string, string) (net.Conn, error)
}

func NewMetadata() *Metadata {
	return &Metadata{Lookup: net.DefaultResolver.LookupIPAddr, Dial: (&net.Dialer{Timeout: 3 * time.Second}).DialContext}
}
func (metadata *Metadata) ValidateLink(ctx context.Context, address string) error {
	model, err := Normalize(Model{URL: address})
	if err != nil {
		return err
	}
	link, err := url.Parse(model.URL)
	if err != nil {
		return err
	}
	if net.ParseIP(link.Hostname()) != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, metadataTimeout)
	defer cancel()
	addresses, err := metadata.Lookup(ctx, link.Hostname())
	if err != nil {
		return err
	}
	return validatePublicAddresses(addresses)
}
func (metadata *Metadata) LookupModel(ctx context.Context, address string) (Model, error) {
	model, err := Normalize(Model{URL: address})
	if err != nil {
		return Model{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, metadataTimeout)
	defer cancel()
	transport := &http.Transport{DialContext: metadata.publicDial, TLSHandshakeTimeout: 3 * time.Second, ResponseHeaderTimeout: 3 * time.Second}
	defer transport.CloseIdleConnections()
	client := &http.Client{Timeout: metadataTimeout, Transport: transport, CheckRedirect: func(req *http.Request, previous []*http.Request) error {
		if !safeLink(req.URL) {
			return ErrUnsafeLink
		}
		if len(previous) >= 3 {
			return errors.New("too many metadata redirects")
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, "GET", address, nil)
	if err != nil {
		return model, err
	}
	response, err := client.Do(req)
	if err != nil {
		return model, err
	}
	defer func() { _ = response.Body.Close() }()
	contentType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil || contentType != "text/html" || response.StatusCode != 200 {
		return model, errors.New("metadata not available")
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, metadataLimit+1))
	if err != nil || len(content) > metadataLimit {
		return model, errors.New("metadata exceeds limit")
	}
	return parseMetadata(model, response.Request.URL, content), nil
}
func (metadata *Metadata) publicDial(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	addresses, err := metadata.Lookup(ctx, host)
	if err != nil {
		return nil, err
	}
	if err := validatePublicAddresses(addresses); err != nil {
		return nil, err
	}
	// Dial the validated address, not the hostname: DNS cannot change between validation and connection.
	return metadata.Dial(ctx, network, net.JoinHostPort(addresses[0].IP.String(), port))
}
func validatePublicAddresses(addresses []net.IPAddr) error {
	if len(addresses) == 0 {
		return errors.New("destination not found")
	}
	for _, candidate := range addresses {
		if !publicIP(candidate.IP) {
			return ErrUnsafeLink
		}
	}
	return nil
}
func parseMetadata(model Model, base *url.URL, content []byte) Model {
	tokenizer := html.NewTokenizer(bytes.NewReader(content))
	for {
		kind := tokenizer.Next()
		if kind == html.ErrorToken {
			break
		}
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		token := tokenizer.Token()
		if token.Data != "meta" {
			continue
		}
		attributes := map[string]string{}
		for _, attribute := range token.Attr {
			attributes[attribute.Key] = attribute.Val
		}
		property := attributes["property"]
		if property == "" {
			property = attributes["name"]
		}
		value := attributes["content"]
		switch property {
		case "og:title":
			if len(value) > 0 && len(value) <= 300 {
				model.Title = value
			}
		case "author":
			if len(value) <= 200 {
				model.Creator = value
			}
		case "og:image":
			reference, err := url.Parse(value)
			if err == nil {
				model.Thumbnail = base.ResolveReference(reference).String()
			}
		}
	}
	normalized, err := Normalize(model)
	if err != nil {
		return model
	}
	return normalized
}
