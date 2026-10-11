package printnext

import (
	"errors"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var modelNumber = regexp.MustCompile(`(?:models/|model/|thing:)([0-9]+)`)
var profileNumber = regexp.MustCompile(`profileId[-=]([0-9]+)`)

const (
	minimumTCPPort = 1
	maximumTCPPort = 65535
)

func Normalize(model Model) (Model, error) {
	link, err := url.Parse(model.URL)
	if err != nil || !safeLink(link) {
		return Model{}, errors.New("enter a public HTTP or HTTPS model link")
	}
	link.Host = strings.ToLower(link.Host)
	model.URL = link.String()
	model.Source = "Other"
	host := strings.TrimPrefix(link.Hostname(), "www.")
	sources := map[string]string{"makerworld.com": "MakerWorld", "printables.com": "Printables", "thingiverse.com": "Thingiverse"}
	if source, ok := sources[host]; ok {
		model.Source = source
	}
	canonical := *link
	canonical.Fragment = ""
	if canonical.Path == "" {
		canonical.Path = "/"
	}
	canonical.Host = canonicalIdentityHost(&canonical)
	model.Identity = canonical.String()
	if match := modelNumber.FindStringSubmatch(link.Path); len(match) > 1 && model.Source != "Other" {
		model.Identity = model.Source + ":" + match[1]
		if profile := profileNumber.FindStringSubmatch(link.Fragment + "&" + link.RawQuery); len(profile) > 1 {
			model.Identity += ":" + profile[1]
		}
	}
	if strings.TrimSpace(model.Title) == "" {
		model.Title = link.Hostname() + link.Path
	}
	if len(model.Title) > 300 || len(model.URL) > 4096 {
		return Model{}, errors.New("model link or title is too long")
	}
	if model.Thumbnail != "" {
		thumbnail, err := url.Parse(model.Thumbnail)
		if err != nil || !safeLink(thumbnail) {
			model.Thumbnail = ""
		}
	}
	return model, nil
}
func canonicalIdentityHost(link *url.URL) string {
	port := link.Port()
	if port == "" {
		return link.Host
	}
	portNumber, _ := strconv.Atoi(port)
	if (link.Scheme == "http" && portNumber == 80) || (link.Scheme == "https" && portNumber == 443) {
		host := link.Hostname()
		if strings.Contains(host, ":") {
			return "[" + host + "]"
		}
		return host
	}
	return net.JoinHostPort(link.Hostname(), strconv.Itoa(portNumber))
}

func safeLink(link *url.URL) bool {
	if link == nil || (link.Scheme != "http" && link.Scheme != "https") || link.User != nil || link.Hostname() == "" || !validPort(link) {
		return false
	}
	host := strings.ToLower(link.Hostname())
	if ip := net.ParseIP(host); ip != nil {
		return publicIP(ip)
	}
	if host == "localhost" || !strings.Contains(host, ".") || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return false
	}
	return true
}

func validPort(link *url.URL) bool {
	port := link.Port()
	if port == "" {
		return !strings.HasSuffix(link.Host, ":")
	}
	value, err := strconv.Atoi(port)
	return err == nil && value >= minimumTCPPort && value <= maximumTCPPort
}

var blockedNetworks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2001::/32"), netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("64:ff9b::/96"), netip.MustParsePrefix("64:ff9b:1::/48"),
}

func publicIP(ip net.IP) bool {
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	address, ok := netip.AddrFromSlice(ip)
	if !ok {
		return false
	}
	address = address.Unmap()
	for _, prefix := range blockedNetworks {
		if prefix.Contains(address) {
			return false
		}
	}
	return true
}
