package server

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/OXeu/authcenter/internal/store"
)

const losslessWebPLogo = "UklGRhwAAABXRUJQVlA4TA8AAAAvAUAAAAcQ/Y/+ByKi/wEA"

func TestClientLogoUploadAndServing(t *testing.T) {
	f := signedInAdministrator(t)
	svg := "\uFEFF" + `<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" width="1200" height="1200"><path d="M0 0h10v10z" style="fill: red"/></svg>`
	for _, tc := range []struct {
		name      string
		mediaType string
		encoded   string
	}{
		{"lossy WebP", "image/webp", "UklGRjwAAABXRUJQVlA4IDAAAADQAQCdASoCAAIAAgA0JaACdLoB+AADsAD+8MQL/yC5YXXI1/8gP+QH/ID/+PIAAAA="},
		{"lossless WebP", "image/webp", losslessWebPLogo},
		{"extended WebP", "image/webp", "UklGRlwAAABXRUJQVlA4WAoAAAAQAAAAAQAAAQAAQUxQSAUAAAAAgICAgABWUDggMAAAANABAJ0BKgIAAgACADQloAJ0ugH4AAOwAP7wxAv/ILlhdcjX/yA/5Af8gP/48gAAAA=="},
		{"SVG", "image/svg+xml", base64.StdEncoding.EncodeToString([]byte(svg))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, input := range []struct{ name, prefix string }{
				{"raw base64", ""},
				{"data URL", "data:" + tc.mediaType + ";base64,"},
			} {
				t.Run(input.name, func(t *testing.T) {
					created := f.request(http.MethodPost, "/api/v1/clients", map[string]any{
						"name": "Application", "redirect_uris": []string{"https://app.example/callback"}, "logo": input.prefix + tc.encoded,
					})
					if created.Code != http.StatusCreated {
						t.Fatal(created.Code, created.Body.String())
					}
					var result struct {
						Client clientView `json:"client"`
					}
					if err := json.Unmarshal(created.Body.Bytes(), &result); err != nil || !result.Client.HasLogo {
						t.Fatal("missing uploaded logo", err)
					}
					got := httptest.NewRecorder()
					f.router.ServeHTTP(got, httptest.NewRequest(http.MethodGet, "/applications/"+result.Client.ID+"/logo", http.NoBody))
					if got.Code != http.StatusOK || got.Header().Get("Content-Type") != tc.mediaType || base64.StdEncoding.EncodeToString(got.Body.Bytes()) != tc.encoded {
						t.Fatal("logo was not served in its original format", got.Code, got.Header())
					}
					if got.Header().Get("X-Content-Type-Options") != "nosniff" {
						t.Fatal("missing nosniff header")
					}
					if tc.mediaType == "image/svg+xml" && got.Header().Get("Content-Security-Policy") != "default-src 'none'; style-src 'unsafe-inline'; sandbox" {
						t.Fatal("unexpected SVG CSP", got.Header().Get("Content-Security-Policy"))
					}
				})
			}
		})
	}
}

func TestRejectInvalidClientLogos(t *testing.T) {
	webp, err := base64.StdEncoding.DecodeString(losslessWebPLogo)
	if err != nil {
		t.Fatal(err)
	}
	truncatedWebP := base64.StdEncoding.EncodeToString(webp[:len(webp)-1])
	webp = webp[:26]
	binary.LittleEndian.PutUint32(webp[4:8], uint32(len(webp)-8))
	binary.LittleEndian.PutUint32(webp[16:20], uint32(len(webp)-20))
	corruptWebP := base64.StdEncoding.EncodeToString(webp)
	encodeSVG := func(svg string) string { return base64.StdEncoding.EncodeToString([]byte(svg)) }
	for _, tc := range []struct{ name, value string }{
		{"truncated WebP", truncatedWebP},
		{"corrupt WebP pixel data", "data:image/webp;base64," + corruptWebP},
		{"oversized WebP dimensions", "UklGRhwAAABXRUJQVlA4TA8AAAAvAAQAAAcQ/Y/+ByKi/wEA"},
		{"mismatched media type", "data:image/svg+xml;base64," + losslessWebPLogo},
		{"script", encodeSVG(`<svg><script/></svg>`)},
		{"foreign object", encodeSVG(`<svg><foreignObject/></svg>`)},
		{"iframe", encodeSVG(`<svg><iframe/></svg>`)},
		{"object", encodeSVG(`<svg><object/></svg>`)},
		{"embed", encodeSVG(`<svg><embed/></svg>`)},
		{"event handler", "data:image/svg+xml;base64," + encodeSVG(`<svg onload="void(0)"/>`)},
		{"javascript URL", encodeSVG(`<svg xmlns:xlink="http://www.w3.org/1999/xlink"><a xlink:href="JaVa&#x09;Script&#58;void(0)"/></svg>`)},
		{"vbscript URL", encodeSVG(`<svg><a href="  VBScript:example"/></svg>`)},
		{"wrong root", encodeSVG(`<html><svg/></html>`)},
		{"multiple roots", encodeSVG(`<svg/><svg/>`)},
		{"malformed SVG", encodeSVG(`<svg><path></svg>`)},
		{"DOCTYPE", encodeSVG(`<!DOCTYPE svg><svg/>`)},
		{"oversized SVG", encodeSVG(`<svg/>` + strings.Repeat(" ", 512*1024))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var client store.OAuthClient
			if err := setClientLogo(&client, tc.value); !errors.Is(err, errBadRequest) {
				t.Fatalf("expected a bad request error, got %v", err)
			}
			if len(client.Logo) != 0 || client.LogoType != "" {
				t.Fatal("invalid logo was stored")
			}
		})
	}
}
