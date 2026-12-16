//go:build darwin

package policy

import (
	"path/filepath"
	"strings"
)

func BrowserScanSupported() bool { return true }

func scanBrowsers() []InstalledBrowser {
	var browsers []InstalledBrowser
	for _, dir := range macAppDirs() {
		bundles, _ := filepath.Glob(filepath.Join(dir, "*.app"))
		for _, bundle := range bundles {
			if browser, ok := macBrowser(bundle, ""); ok {
				browsers = append(browsers, browser)
			}
		}
	}
	sortBrowsers(browsers)
	return browsers
}

// ShouldQuitBrowser checks the running app's identity against its own metadata.
// An unreadable bundle or a registration for only one URL scheme is insufficient.
func ShouldQuitBrowser(bundle, identifier string) bool {
	if identifier == "" || !filepath.IsAbs(bundle) {
		return false
	}
	browser, ok := macBrowser(bundle, identifier)
	return ok && !browser.Managed()
}

func macBrowser(bundle, expectedID string) (InstalledBrowser, bool) {
	info, err := readInfoPlist(filepath.Join(bundle, "Contents", "Info.plist"))
	id, _ := info["CFBundleIdentifier"].(string)
	exe, _ := info["CFBundleExecutable"].(string)
	if err != nil || id == "" || (expectedID != "" && id != expectedID) ||
		exe == "" || filepath.Base(exe) != exe || exe == "." || exe == ".." {
		return InstalledBrowser{}, false
	}
	var kind Kind
	for k, domain := range chromiumDomain {
		if id == domain {
			kind = k
		}
	}
	for _, gecko := range geckoBrowsers() {
		if id == gecko.Root {
			kind = gecko.Kind
		}
	}
	if kind == "" && !declaresWebBrowser(info) {
		return InstalledBrowser{}, false
	}
	return InstalledBrowser{
		Name: strings.TrimSuffix(filepath.Base(bundle), ".app"),
		Exe:  filepath.Join(bundle, "Contents", "MacOS", exe),
		Kind: kind,
	}, true
}

// Require web URL handling and HTML documents so ordinary link helpers
// and native apps with a custom URL scheme are left alone.
func declaresWebBrowser(info map[string]any) bool {
	var http, https bool
	types, _ := info["CFBundleURLTypes"].([]any)
	for _, item := range types {
		entry, _ := item.(map[string]any)
		for _, scheme := range plistStrings(entry["CFBundleURLSchemes"]) {
			switch strings.ToLower(scheme) {
			case "http":
				http = true
			case "https":
				https = true
			}
		}
	}
	if !http || !https {
		return false
	}
	docs, _ := info["CFBundleDocumentTypes"].([]any)
	for _, item := range docs {
		doc, _ := item.(map[string]any)
		for _, key := range []string{"LSItemContentTypes", "CFBundleTypeExtensions", "CFBundleTypeMIMETypes"} {
			for _, value := range plistStrings(doc[key]) {
				switch strings.ToLower(value) {
				case "public.html", "html", "htm", "text/html":
					return true
				}
			}
		}
	}
	return false
}
