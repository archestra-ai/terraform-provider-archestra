package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// The first release with banner tones and links.
const siteNotificationToneMinimumAPIVersion = "1.6.0-rc.8"

// The organization's one notification is created, edited in place, cleared of
// its expiry, imported and removed.
func TestAccSiteNotificationResource(t *testing.T) {
	const name = "archestra_site_notification.test"
	// Dismissible banners arrived in 1.5.0-rc.39; older releases ignore the flag.
	dismissible := "true"
	if os.Getenv("TF_ACC") != "" && testAccAPIVersionAtLeast(t, "1.5.0-rc.39") {
		dismissible = "false"
	}
	// Older releases save no tone or link.
	toneAndLink, tone, linkURL := "", "info", ""
	if os.Getenv("TF_ACC") != "" && testAccAPIVersionAtLeast(t, siteNotificationToneMinimumAPIVersion) {
		tone, linkURL = "warning", "https://status.example.com/maintenance"
		toneAndLink = `
  tone        = "` + tone + `"
  link_text   = "Status page"
  link_url    = "` + linkURL + `"`
	}
	created := `
resource "archestra_site_notification" "test" {
  content    = "tf-acc: maintenance on Saturday"
  expires_at = "2099-01-01T00:00:00Z"
  is_active  = false
}
`
	updated := `
resource "archestra_site_notification" "test" {
  content     = "tf-acc: maintenance moved to Sunday"
  is_active   = false
  dismissible = ` + dismissible + toneAndLink + `
}
`
	checkLink := resource.TestCheckNoResourceAttr(name, "link_url")
	if linkURL != "" {
		checkLink = resource.TestCheckResourceAttr(name, "link_url", linkURL)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: created,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(name, "id"),
					resource.TestCheckResourceAttr(name, "expires_at", "2099-01-01T00:00:00Z"),
					resource.TestCheckResourceAttr(name, "is_active", "false"),
					resource.TestCheckResourceAttr(name, "dismissible", "true"),
					resource.TestCheckResourceAttr(name, "tone", "info"),
					resource.TestCheckNoResourceAttr(name, "link_url"),
				),
			},
			{Config: created, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}},
			{
				Config: updated,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "content", "tf-acc: maintenance moved to Sunday"),
					resource.TestCheckNoResourceAttr(name, "expires_at"),
					resource.TestCheckResourceAttr(name, "dismissible", dismissible),
					resource.TestCheckResourceAttr(name, "tone", tone),
					checkLink,
				),
			},
			{ResourceName: name, ImportState: true, ImportStateVerify: true},
			{
				Config: created,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "tone", "info"),
					resource.TestCheckNoResourceAttr(name, "link_text"),
					resource.TestCheckNoResourceAttr(name, "link_url"),
				),
			},
		},
	})
}

// fakeSiteNotificationAPI stores the organization's notification. A release
// without tones ignores the tone and link it is sent and returns neither.
type fakeSiteNotificationAPI struct {
	mu           sync.Mutex
	notification map[string]any
	hasTones     bool
}

func (f *fakeSiteNotificationAPI) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if req.URL.Path == "/health" {
		fmt.Fprint(w, `{"version":"1.6.0"}`)
		return
	}
	switch req.Method {
	case http.MethodPost, http.MethodPut:
		var body map[string]any
		_ = json.NewDecoder(req.Body).Decode(&body)
		if req.Method == http.MethodPost {
			f.notification = map[string]any{"id": "notification", "createdAt": "2026-01-01T00:00:00Z", "expiresAt": nil}
			if f.hasTones {
				f.notification["tone"], f.notification["linkText"], f.notification["linkUrl"] = "info", nil, nil
			}
		}
		for key, value := range body {
			if _, known := f.notification[key]; known || (key != "tone" && key != "linkText" && key != "linkUrl") {
				f.notification[key] = value
			}
		}
	case http.MethodDelete:
		f.notification = nil
		fmt.Fprint(w, `{}`)
		return
	}
	_ = json.NewEncoder(w).Encode(f.notification)
}

// The tone and link are set, read back without a diff and cleared, and a
// release that drops them says so.
func TestSiteNotificationToneAndLink(t *testing.T) {
	const name = "archestra_site_notification.test"
	const toneAndLink = `
  tone      = "critical"
  link_text = "Status page"
  link_url  = "https://status.example.com"`
	config := func(url, attributes string) string {
		return fmt.Sprintf(`provider "archestra" {
  base_url = %q
  api_key  = "fixture-key"
}
resource "archestra_site_notification" "test" {
  content = "Maintenance on Saturday"%s
}`, url, attributes)
	}
	emptyPlan := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}

	t.Run("saved", func(t *testing.T) {
		server := httptest.NewServer(&fakeSiteNotificationAPI{hasTones: true})
		defer server.Close()
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				{
					Config: config(server.URL, toneAndLink),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(name, "tone", "critical"),
						resource.TestCheckResourceAttr(name, "link_text", "Status page"),
						resource.TestCheckResourceAttr(name, "link_url", "https://status.example.com"),
					),
				},
				{Config: config(server.URL, toneAndLink), ConfigPlanChecks: emptyPlan},
				{
					Config: config(server.URL, ""),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(name, "tone", "info"),
						resource.TestCheckNoResourceAttr(name, "link_text"),
						resource.TestCheckNoResourceAttr(name, "link_url"),
					),
				},
			},
		})
	})

	t.Run("dropped by an older release", func(t *testing.T) {
		server := httptest.NewServer(&fakeSiteNotificationAPI{})
		defer server.Close()
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				{Config: config(server.URL, "")},
				{Config: config(server.URL, ""), ConfigPlanChecks: emptyPlan},
				{Config: config(server.URL, toneAndLink), ExpectError: regexp.MustCompile(`Banner Setting Not Supported`)},
			},
		})
	})

	t.Run("rejected at plan", func(t *testing.T) {
		server := httptest.NewServer(&fakeSiteNotificationAPI{hasTones: true})
		defer server.Close()
		steps := []resource.TestStep{}
		for attributes, message := range map[string]string{
			`
  link_text = "Status page"`: `(?s)link_url.*must be specified`,
			`
  link_text = "Status page "
  link_url  = "https://status.example.com"`: `must not start or end with a space`,
			`
  link_text = "Status page"
  link_url  = "ftp://status.example.com"`: `must be a URL that starts with`,
		} {
			steps = append(steps, resource.TestStep{Config: config(server.URL, attributes), PlanOnly: true, ExpectError: regexp.MustCompile(message)})
		}
		resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: steps})
	})
}
