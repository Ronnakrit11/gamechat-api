package platform

// ModuleInfo describes one gate-able feature in the product. Key mirrors the
// frontend route path (see web/components/dashboard-sidebar.tsx navSections)
// so a package's Modules []string can be matched directly against a request
// path prefix without a separate mapping table.
type ModuleInfo struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Group string `json:"group"`
}

// ModuleRegistry is the canonical list of gate-able modules, kept in sync
// with web/components/dashboard-sidebar.tsx's navSections + channels + settings.
var ModuleRegistry = []ModuleInfo{
	// ข้อความ
	{Key: "/inbox", Label: "ข้อความ", Group: "ข้อความ"},
	{Key: "/broadcast", Label: "บรอดแคส", Group: "ข้อความ"},

	// AI & บอท
	{Key: "/knowledge", Label: "ความรู้บอท", Group: "AI & บอท"},
	{Key: "/ai-knowledge", Label: "ความรู้ AI", Group: "AI & บอท"},
	{Key: "/ai-auto-reply", Label: "AI ตอบอัตโนมัติ", Group: "AI & บอท"},

	// การตลาด
	{Key: "/flow-management", Label: "Remarketing", Group: "การตลาด"},
	{Key: "/greeting-message", Label: "Greeting Message", Group: "การตลาด"},
	{Key: "/bookings", Label: "การจอง", Group: "การตลาด"},

	// จัดการระบบ
	{Key: "/admins", Label: "แอดมิน", Group: "จัดการระบบ"},
	{Key: "/admin-stats", Label: "กราฟการทำงาน", Group: "จัดการระบบ"},
	{Key: "/owner", Label: "ผู้ดูแลระบบ", Group: "จัดการระบบ"},
	{Key: "/telegram-notify", Label: "เทเลแกรมแจ้งเตือน", Group: "จัดการระบบ"},

	// คลินิก
	{Key: "/clinic", Label: "แดชบอร์ดคลินิก", Group: "คลินิก"},
	{Key: "/clinics", Label: "สาขาคลินิก", Group: "คลินิก"},
	{Key: "/patients", Label: "ทะเบียนคนไข้", Group: "คลินิก"},
	{Key: "/appointments", Label: "นัดหมาย", Group: "คลินิก"},
	{Key: "/doctors", Label: "แพทย์", Group: "คลินิก"},
	{Key: "/examination-rooms", Label: "ห้องตรวจ", Group: "คลินิก"},
	{Key: "/clinic-services", Label: "บริการ/หัตถการ", Group: "คลินิก"},
	{Key: "/booking-settings", Label: "ตั้งค่าคิว & มัดจำ", Group: "คลินิก"},
	{Key: "/medications", Label: "คลังยา", Group: "คลินิก"},
	{Key: "/opd-visits", Label: "OPD วันนี้", Group: "คลินิก"},
	{Key: "/form-settings", Label: "ตั้งค่าฟอร์ม", Group: "คลินิก"},

	// สปา / นวด
	{Key: "/spa-branches", Label: "สาขาสปา", Group: "สปา / นวด"},
	{Key: "/spa-dashboard", Label: "แดชบอร์ดสปา", Group: "สปา / นวด"},
	{Key: "/spa-bookings", Label: "จองคิวสปา", Group: "สปา / นวด"},
	{Key: "/therapists", Label: "เทอราปิสต์", Group: "สปา / นวด"},
	{Key: "/spa-services", Label: "บริการสปา", Group: "สปา / นวด"},
	{Key: "/spa-rooms", Label: "ห้องนวด", Group: "สปา / นวด"},
	{Key: "/spa-billing", Label: "ใบเสร็จ", Group: "สปา / นวด"},
	{Key: "/spa-memberships", Label: "สมาชิก / แพ็คเกจ", Group: "สปา / นวด"},
	{Key: "/spa-reviews", Label: "รีวิว", Group: "สปา / นวด"},

	// ธุรกิจ
	{Key: "/packages", Label: "แพคเกจ", Group: "ธุรกิจ"},
	{Key: "/products", Label: "สินค้า", Group: "ธุรกิจ"},
	{Key: "/documents", Label: "เอกสาร", Group: "ธุรกิจ"},

	// ERP
	{Key: "/erp-dashboard", Label: "ERP Dashboard", Group: "ERP"},
	{Key: "/erp-finance", Label: "รายรับ-รายจ่าย", Group: "ERP"},
	{Key: "/erp-payments", Label: "ชำระเงิน", Group: "ERP"},
	{Key: "/erp-settlement", Label: "สรุปยอดรายวัน", Group: "ERP"},
	{Key: "/erp-bank-accounts", Label: "บัญชีธนาคาร", Group: "ERP"},
	{Key: "/erp-categories", Label: "หมวดหมู่การเงิน", Group: "ERP"},

	// คลังสินค้า
	{Key: "/inv-dashboard", Label: "คลัง Dashboard", Group: "คลังสินค้า"},
	{Key: "/inv-items", Label: "สินค้า/วัตถุดิบ", Group: "คลังสินค้า"},
	{Key: "/inv-movements", Label: "รับเข้า/จ่ายออก", Group: "คลังสินค้า"},
	{Key: "/inv-stock-count", Label: "ตรวจนับสต็อก", Group: "คลังสินค้า"},

	// CRM ลูกค้า
	{Key: "/crm-customers", Label: "ลูกค้า CRM", Group: "CRM ลูกค้า"},
	{Key: "/crm-loyalty", Label: "Loyalty แต้มสะสม", Group: "CRM ลูกค้า"},

	// คอร์ส & ค่ามือ
	{Key: "/course-bundles", Label: "คอร์ส/Bundle", Group: "คอร์ส & ค่ามือ"},
	{Key: "/course-purchases", Label: "ซื้อ/ใช้คอร์ส", Group: "คอร์ส & ค่ามือ"},
	{Key: "/doctor-fees", Label: "สรุปค่ามือหมอ", Group: "คอร์ส & ค่ามือ"},

	// โชว์รูม / ศูนย์ซ่อม
	{Key: "/car-dashboard", Label: "Dashboard รถ", Group: "โชว์รูม / ศูนย์ซ่อม"},
	{Key: "/showrooms", Label: "โชว์รูม", Group: "โชว์รูม / ศูนย์ซ่อม"},
	{Key: "/cars", Label: "รถในสต็อก", Group: "โชว์รูม / ศูนย์ซ่อม"},
	{Key: "/car-parts", Label: "อะไหล่/อุปกรณ์", Group: "โชว์รูม / ศูนย์ซ่อม"},
	{Key: "/car-customers", Label: "ลูกค้ารถ", Group: "โชว์รูม / ศูนย์ซ่อม"},
	{Key: "/car-bookings", Label: "จองรถ", Group: "โชว์รูม / ศูนย์ซ่อม"},
	{Key: "/service-jobs", Label: "งานซ่อม/อู่สี", Group: "โชว์รูม / ศูนย์ซ่อม"},

	// API Integration
	{Key: "/integration-settings", Label: "ตั้งค่า API Keys", Group: "API Integration"},
	{Key: "/api-docs", Label: "API Docs", Group: "API Integration"},
	{Key: "/integration-lis", Label: "ผล Lab (LIS)", Group: "API Integration"},
	{Key: "/integration-pacs", Label: "ผล Radiology (PACS)", Group: "API Integration"},

	// ช่องทาง
	{Key: "/channels/line", Label: "ไลน์", Group: "ช่องทาง"},
	{Key: "/channels/whatsapp", Label: "วอทส์แอป", Group: "ช่องทาง"},
	{Key: "/channels/tiktokshop", Label: "ติ๊กต๊อก ช็อป", Group: "ช่องทาง"},
	{Key: "/channels/facebook", Label: "เฟซบุ๊ก เมสเซนเจอร์", Group: "ช่องทาง"},
	{Key: "/channels/instagram", Label: "อินสตาแกรม", Group: "ช่องทาง"},
	{Key: "/channels/telegram", Label: "เทเลแกรม", Group: "ช่องทาง"},

	// Settings
	{Key: "/settings", Label: "Settings", Group: "Settings"},
}

// ValidModuleKeys returns the set of registry keys for fast membership checks.
func ValidModuleKeys() map[string]bool {
	set := make(map[string]bool, len(ModuleRegistry))
	for _, m := range ModuleRegistry {
		set[m.Key] = true
	}
	return set
}
