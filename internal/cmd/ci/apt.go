package main

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const aptPath = "build/apt"

type aptEntry struct {
	meta        debMetadata
	downloadURL string
	packageID   string
	arch        string
	version     string
}

type landingRelease struct {
	tag                string
	version            string
	isPrerelease       bool
	tipaURL            string
	trollAppsSourceURL string
}

func buildAPTRepository() {
	repository := githubRepository()
	owner, repo, _ := strings.Cut(repository, "/")
	baseURL := "https://" + strings.ToLower(owner) + ".github.io/" + repo + "/"

	var (
		entries       []aptEntry
		stableLanding landingRelease
		nightlyLand   landingRelease
		iconURL       string
	)
	for _, rel := range listReleases(repository) {
		if rel.Draft {
			continue
		}
		assetURLs := make(map[string]string, len(rel.Assets))
		for _, asset := range rel.Assets {
			assetURLs[asset.Name] = asset.BrowserDownloadURL
		}
		if iconURL == "" && assetURLs["icon.png"] != "" {
			iconURL = assetURLs["icon.png"]
		}
		metadataURL := assetURLs["metadata.json"]
		if metadataURL == "" {
			continue
		}
		var meta metadata
		if err := json.Unmarshal(httpGetBytes(metadataURL), &meta); err != nil || len(meta.Packages) == 0 {
			continue
		}
		for _, pkg := range meta.Packages {
			downloadURL := assetURLs[pkg.Asset]
			if downloadURL == "" {
				continue
			}
			entries = append(entries, aptEntry{
				meta:        pkg,
				downloadURL: downloadURL,
				packageID:   controlField(pkg.Control, "Package"),
				arch:        controlField(pkg.Control, "Architecture"),
				version:     controlField(pkg.Control, "Version"),
			})
		}
		trollAppsSource := "https://github.com/" + repository + "/releases/download/" + rel.TagName + "/trollapps.json"
		if !rel.Prerelease {
			trollAppsSource = "https://github.com/" + repository + "/releases/latest/download/trollapps.json"
		}
		candidate := landingRelease{
			tag:                rel.TagName,
			version:            meta.Version,
			isPrerelease:       rel.Prerelease,
			tipaURL:            assetURLs["Swipterm.tipa"],
			trollAppsSourceURL: trollAppsSource,
		}
		if !rel.Prerelease && stableLanding.tag == "" {
			stableLanding = candidate
		} else if rel.TagName == "nightly" && nightlyLand.tag == "" {
			nightlyLand = candidate
		}
	}

	slices.SortFunc(entries, func(a, b aptEntry) int {
		return cmp.Or(
			cmp.Compare(a.packageID, b.packageID),
			cmp.Compare(a.arch, b.arch),
			cmp.Compare(a.version, b.version),
			cmp.Compare(a.downloadURL, b.downloadURL),
		)
	})

	featured := stableLanding
	if featured.tag == "" {
		featured = nightlyLand
	}

	if err := os.RemoveAll(aptPath); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(aptPath, 0o755); err != nil {
		log.Fatal(err)
	}

	iconFieldURL := ""
	if iconURL != "" {
		if err := os.WriteFile(filepath.Join(aptPath, "CydiaIcon.png"), httpGetBytes(iconURL), 0o644); err != nil {
			log.Fatal(err)
		}
		iconFieldURL = baseURL + "CydiaIcon.png"
	}

	var packagesBuilder strings.Builder
	for i, entry := range entries {
		if i > 0 {
			packagesBuilder.WriteByte('\n')
		}
		control := strings.TrimSpace(entry.meta.Control)
		if iconFieldURL != "" {
			control = strings.TrimRight(setControlField(control, "Icon", iconFieldURL), "\n")
		}
		fmt.Fprintf(
			&packagesBuilder,
			"%s\nFilename: %s\nSize: %d\nMD5sum: %s\nSHA1: %s\nSHA256: %s\nSHA512: %s\n",
			control,
			entry.downloadURL,
			entry.meta.Size,
			entry.meta.MD5,
			entry.meta.SHA1,
			entry.meta.SHA256,
			entry.meta.SHA512,
		)
	}
	packagesRaw := []byte(packagesBuilder.String())
	var packagesGzBuf bytes.Buffer
	gzWriter, err := gzip.NewWriterLevel(&packagesGzBuf, gzip.BestCompression)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := gzWriter.Write(packagesRaw); err != nil {
		log.Fatal(err)
	}
	if err := gzWriter.Close(); err != nil {
		log.Fatal(err)
	}
	packagesGz := packagesGzBuf.Bytes()

	if err := os.WriteFile(filepath.Join(aptPath, "Packages"), packagesRaw, 0o644); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(aptPath, "Packages.gz"), packagesGz, 0o644); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(aptPath, "Release"), []byte(renderAPTRelease(packagesRaw, packagesGz)), 0o644); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(aptPath, ".nojekyll"), nil, 0o644); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(aptPath, "index.html"), []byte(renderLandingPage(repository, baseURL, featured, iconFieldURL != "")), 0o644); err != nil {
		log.Fatal(err)
	}
}

func httpGetBytes(targetURL string) []byte {
	for attempt := range 4 {
		if attempt > 0 {
			time.Sleep(time.Second << (attempt - 1))
		}
		response, err := http.Get(targetURL)
		if err != nil {
			log.Print(err)
			continue
		}
		if slices.Contains(transientStatusCodes, response.StatusCode) {
			response.Body.Close()
			log.Print("GET ", targetURL, ": ", response.Status)
			continue
		}
		if response.StatusCode != http.StatusOK {
			response.Body.Close()
			log.Fatalf("GET %s: %s", targetURL, response.Status)
		}
		data, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil {
			log.Fatal(err)
		}
		return data
	}
	log.Fatalf("GET %s: retries exhausted", targetURL)
	return nil
}

func renderAPTRelease(packagesRaw, packagesGz []byte) string {
	// Sileo rejects repositories whose Release omits Architectures or Components (Sileo RepoManager.swift:629-656).
	rawMD5, gzMD5 := md5.Sum(packagesRaw), md5.Sum(packagesGz)
	rawSHA1, gzSHA1 := sha1.Sum(packagesRaw), sha1.Sum(packagesGz)
	rawSHA256, gzSHA256 := sha256.Sum256(packagesRaw), sha256.Sum256(packagesGz)
	rawSHA512, gzSHA512 := sha512.Sum512(packagesRaw), sha512.Sum512(packagesGz)
	return fmt.Sprintf(
		"Origin: Swipterm\nLabel: Swipterm\nSuite: stable\nVersion: 1.0\nCodename: swipterm\nArchitectures: iphoneos-arm64 iphoneos-arm64e\nComponents: main\nDescription: %s\nDate: %s\nMD5Sum:\n %x %d Packages\n %x %d Packages.gz\nSHA1:\n %x %d Packages\n %x %d Packages.gz\nSHA256:\n %x %d Packages\n %x %d Packages.gz\nSHA512:\n %x %d Packages\n %x %d Packages.gz\n",
		packageDescription,
		time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 +0000"),
		rawMD5, len(packagesRaw), gzMD5, len(packagesGz),
		rawSHA1, len(packagesRaw), gzSHA1, len(packagesGz),
		rawSHA256, len(packagesRaw), gzSHA256, len(packagesGz),
		rawSHA512, len(packagesRaw), gzSHA512, len(packagesGz),
	)
}

func renderLandingPage(repository, baseURL string, featured landingRelease, hasIcon bool) string {
	repoURL := "https://github.com/" + repository
	sileoURL := "sileo://source/" + baseURL
	zebraURL := "zbra://sources/add/" + baseURL
	cydiaURL := "cydia://url/https://cydia.saurik.com/api/share#?source=" + url.QueryEscape(baseURL)

	iconTag := ""
	if hasIcon {
		iconTag = `<img class="icon" src="CydiaIcon.png" alt="Swipterm">`
	}
	var trollStoreSection strings.Builder
	if featured.tipaURL != "" {
		trollAppsURL := "trollapps://add?url=" + url.QueryEscape(featured.trollAppsSourceURL)
		trollStoreURL := "apple-magnifier://install?url=" + url.QueryEscape(featured.tipaURL)
		fmt.Fprintf(&trollStoreSection, `
    <section class="panel">
      <h2>TrollStore</h2>
      <div class="actions">
        <a class="button primary" href="%s">Add to TrollApps</a>
        <a class="button" href="%s">Install in TrollStore</a>
      </div>
    </section>`,
			html.EscapeString(trollAppsURL),
			html.EscapeString(trollStoreURL),
		)
	}

	return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Swipterm Repository</title>
<style>
:root { color-scheme: light dark; --bg: #f5f5f7; --card: #fff; --ink: #1d1d1f; --muted: #6e6e73; --border: rgba(0,0,0,.08); --accent: #0071e3; --btn: rgba(0,0,0,.05); }
@media (prefers-color-scheme: dark) { :root { --bg: #0b0c10; --card: #16181d; --ink: #f5f5f7; --muted: #98989d; --border: rgba(255,255,255,.1); --accent: #0a84ff; --btn: rgba(255,255,255,.08); } }
* { box-sizing: border-box; }
body { margin: 0; min-height: 100vh; padding: 32px 20px; background: var(--bg); color: var(--ink); display: flex; align-items: center; justify-content: center; font: 16px/1.5 -apple-system, BlinkMacSystemFont, system-ui, sans-serif; }
.container { width: min(480px, 100%%); background: var(--card); border: 1px solid var(--border); border-radius: 24px; padding: 32px 28px; }
.header { text-align: center; margin-bottom: 24px; }
.icon { width: 72px; height: 72px; border-radius: 16px; display: block; margin: 0 auto 14px; }
h1 { margin: 0; font-size: 26px; }
.subtitle { margin: 8px 0 0; color: var(--muted); }
.panel { border-top: 1px solid var(--border); padding-top: 18px; margin-top: 18px; }
h2 { margin: 0 0 12px; font-size: 13px; text-transform: uppercase; letter-spacing: .04em; color: var(--muted); }
code { display: block; padding: 10px 12px; margin-bottom: 12px; border-radius: 12px; background: var(--btn); font: 13px/1.4 ui-monospace, SFMono-Regular, Menlo, monospace; overflow-x: auto; }
.actions { display: flex; flex-wrap: wrap; gap: 10px; }
.button { flex: 1 1 130px; text-align: center; text-decoration: none; padding: 10px 14px; border-radius: 12px; font-size: 14px; font-weight: 600; color: var(--ink); background: var(--btn); }
.button.primary { background: var(--accent); color: #fff; }
.footer { margin-top: 22px; padding-top: 16px; border-top: 1px solid var(--border); text-align: center; font-size: 13px; }
.footer a { color: var(--accent); text-decoration: none; }
</style>
</head>
<body>
  <main class="container">
    <div class="header">
      %s
      <h1>Swipterm</h1>
      <p class="subtitle">%s</p>
    </div>
    <section class="panel">
      <h2>APT Repository</h2>
      <code>%s</code>
      <div class="actions">
        <a class="button primary" href="%s">Add to Sileo</a>
        <a class="button" href="%s">Add to Zebra</a>
        <a class="button" href="%s">Add to Cydia</a>
      </div>
    </section>%s
    <footer class="footer">
      <a href="%s">GitHub</a> · <a href="%s/releases">Releases</a>
    </footer>
  </main>
</body>
</html>
`,
		iconTag,
		html.EscapeString(packageDescription),
		html.EscapeString(baseURL),
		html.EscapeString(sileoURL),
		html.EscapeString(zebraURL),
		html.EscapeString(cydiaURL),
		trollStoreSection.String(),
		html.EscapeString(repoURL),
		html.EscapeString(repoURL),
	)
}
