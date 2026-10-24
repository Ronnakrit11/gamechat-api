package middleware

import "strings"

// menuRule maps an API path prefix (relative to /api) to the sidebar menu URLs
// that grant access to it. A sub-admin whose JWT carries an allowed_menus list
// may call the prefix only if at least one of these menus was granted to them.
type menuRule struct {
	prefix string
	menus  []string
}

var (
	clinicMenus   = []string{"/clinic", "/clinics", "/patients", "/appointments", "/doctors", "/examination-rooms", "/clinic-services", "/booking-settings", "/medications", "/opd-visits", "/form-settings"}
	ttmMenus      = []string{"/ttm-records", "/ttm-treatments", "/ttm-formulas", "/ttm-packages", "/ttm-appointments", "/ttm-assessments"}
	spaMenus      = []string{"/spa-branches", "/spa-dashboard", "/spa-bookings", "/therapists", "/spa-services", "/spa-rooms", "/spa-billing", "/spa-memberships", "/spa-reviews"}
	businessMenus = []string{"/packages", "/products", "/documents"}
	erpMenus      = []string{"/erp-dashboard", "/erp-finance", "/erp-payments", "/erp-settlement", "/erp-bank-accounts", "/erp-categories"}
	invMenus      = []string{"/inv-dashboard", "/inv-items", "/inv-movements", "/inv-stock-count"}
	crmMenus      = []string{"/crm-customers", "/crm-loyalty"}
	courseMenus   = []string{"/course-bundles", "/course-purchases", "/doctor-fees"}
	carMenus      = []string{"/car-dashboard", "/showrooms", "/cars", "/car-parts", "/car-customers", "/car-bookings", "/service-jobs"}
	apiMenus      = []string{"/integration-settings", "/api-docs", "/integration-lis", "/integration-pacs"}
)

// Prefixes not listed here (inbox, channels, tags, auth, admins, ...) are not
// menu-gated.
var menuRules = []menuRule{
	{"ai-knowledge", []string{"/ai-knowledge"}},
	{"ai-settings", []string{"/ai-auto-reply"}},
	{"knowledge", []string{"/knowledge"}},
	{"bot-defaults", []string{"/bot-defaults"}},
	{"broadcast", []string{"/broadcast"}},
	{"follow-up-flows", []string{"/flow-management"}},
	{"greeting-messages", []string{"/greeting-message"}},
	{"bookings", []string{"/bookings"}},

	{"patients", clinicMenus},
	{"clinics", clinicMenus},
	{"doctors", clinicMenus},
	{"clinic-services", clinicMenus},
	{"clinic-booking", clinicMenus},
	{"examination-rooms", clinicMenus},
	{"appointments", clinicMenus},
	{"treatments", clinicMenus},
	{"medications", clinicMenus},
	{"prescriptions", clinicMenus},
	{"opd-visits", clinicMenus},
	{"medical-certificates", clinicMenus},
	{"referrals", clinicMenus},
	{"consent-forms", clinicMenus},

	{"ttm/", ttmMenus},

	{"spa-", spaMenus},
	{"therapists", spaMenus},

	{"packages", businessMenus},
	{"products", businessMenus},
	{"documents", businessMenus},
	{"company-info", businessMenus},

	{"finance-categories", erpMenus},
	{"bank-accounts", erpMenus},
	{"finance", erpMenus},
	{"payments", erpMenus},

	{"inventory", invMenus},
	{"stock-movements", invMenus},
	{"stock-counts", invMenus},

	{"crm-", crmMenus},

	{"course-", courseMenus},
	{"doctor-fees", courseMenus},

	{"showrooms", carMenus},
	{"cars", carMenus},
	{"car-", carMenus},
	{"service-jobs", carMenus},

	{"integration/", apiMenus},
}

// menuAccessAllowed reports whether a request path (e.g. "/api/patients/1") is
// permitted for a sub-admin granted the given menus. Paths outside any rule are
// allowed.
func menuAccessAllowed(path string, allowed []string) bool {
	p := strings.TrimPrefix(path, "/api/")
	if p == path {
		return true
	}
	for _, rule := range menuRules {
		if !strings.HasPrefix(p, rule.prefix) {
			continue
		}
		// A bare word prefix must end at a segment boundary ("cars" != "cars-x")
		if !strings.HasSuffix(rule.prefix, "/") && !strings.HasSuffix(rule.prefix, "-") {
			if rest := p[len(rule.prefix):]; rest != "" && rest[0] != '/' && rest[0] != '?' {
				continue
			}
		}
		for _, m := range rule.menus {
			for _, a := range allowed {
				if a == m {
					return true
				}
			}
		}
		return false
	}
	return true
}
