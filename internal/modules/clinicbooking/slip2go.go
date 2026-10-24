package clinicbooking

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

const defaultSlip2GoBaseURL = "https://connect.slip2go.com"

// Slip2Go response codes (https://slip2go.com/guide/response).
const (
	slipFound         = "200000"
	slipValid         = "200200"
	slipWrongReceiver = "200401"
	slipWrongAmount   = "200402"
	slipWrongDate     = "200403"
	slipNotFound      = "200404"
	slipFake          = "200500"
	slipDuplicate     = "200501"
	slipBankError     = "200502"
	slipBadQR         = "400001"
	slipBadFile       = "400002"
	slipBadToken      = "401001"
)

type SlipResult struct {
	OK        bool
	Code      string
	Message   string
	TransRef  string
	Amount    float64
	UserError string // Thai text safe to show the customer
}

type slip2goResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    *struct {
		TransRef string  `json:"transRef"`
		Amount   float64 `json:"amount"`
	} `json:"data"`
}

type receiverCondition struct {
	AccountType   string `json:"accountType,omitempty"`
	AccountNameTH string `json:"accountNameTH,omitempty"`
	AccountNumber string `json:"accountNumber,omitempty"`
}

type slipPayload struct {
	CheckDuplicate bool                `json:"checkDuplicate"`
	CheckReceiver  []receiverCondition `json:"checkReceiver,omitempty"`
	CheckAmount    struct {
		Type   string `json:"type"`
		Amount string `json:"amount"`
	} `json:"checkAmount"`
}

// VerifySlipImage uploads the slip image to Slip2Go and checks amount (>= minAmount), duplicate and receiver.
func VerifySlipImage(ctx context.Context, st *Settings, imageURL string, minAmount float64) (*SlipResult, error) {
	if st.Slip2GoSecret == "" {
		return nil, fmt.Errorf("slip2go secret not configured")
	}
	img, contentType, err := downloadImage(ctx, imageURL)
	if err != nil {
		return nil, fmt.Errorf("download slip image: %w", err)
	}

	var p slipPayload
	p.CheckDuplicate = true
	p.CheckAmount.Type = "gte"
	p.CheckAmount.Amount = strconv.FormatFloat(minAmount, 'f', -1, 64)
	// Bank slips mask the receiver account and often omit the PromptPay proxy, so the name is the
	// most reliable receiver check; type/number are applied only when the owner filled them in.
	if st.ReceiverAccountNumber != "" || st.ReceiverAccountName != "" {
		p.CheckReceiver = append(p.CheckReceiver, receiverCondition{
			AccountType: st.ReceiverAccountType, AccountNumber: st.ReceiverAccountNumber, AccountNameTH: st.ReceiverAccountName,
		})
	}
	payload, _ := json.Marshal(p)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="file"; filename="slip.jpg"`)
	h.Set("Content-Type", contentType)
	fw, _ := mw.CreatePart(h)
	fw.Write(img)
	mw.WriteField("payload", string(payload))
	mw.Close()

	base := strings.TrimRight(st.Slip2GoBaseURL, "/")
	if base == "" {
		base = defaultSlip2GoBaseURL
	}
	// The guide shows the raw secret as the Authorization value, while Slip2Go's own samples use a
	// Bearer prefix; try Bearer first and fall back to the raw key on an invalid-token reply.
	for _, prefix := range []string{"Bearer ", ""} {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/verify-slip/qr-image/info", bytes.NewReader(body.Bytes()))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("Authorization", prefix+st.Slip2GoSecret)

		resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
		if err != nil {
			return nil, fmt.Errorf("slip2go request: %w", err)
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()

		var sr slip2goResponse
		if err := json.Unmarshal(raw, &sr); err != nil {
			return nil, fmt.Errorf("slip2go bad response (HTTP %d): %s", resp.StatusCode, string(raw))
		}
		if sr.Code == slipBadToken && prefix != "" {
			continue
		}
		return interpretSlip(&sr), nil
	}
	return nil, fmt.Errorf("slip2go rejected the secret key (401001)")
}

func interpretSlip(sr *slip2goResponse) *SlipResult {
	res := &SlipResult{Code: sr.Code, Message: sr.Message}
	switch sr.Code {
	case slipFound, slipValid:
		if sr.Data == nil || sr.Data.TransRef == "" {
			res.UserError = "อ่านข้อมูลสลิปไม่สำเร็จ กรุณาส่งรูปสลิปที่ชัดเจนอีกครั้ง"
			return res
		}
		res.OK, res.TransRef, res.Amount = true, sr.Data.TransRef, sr.Data.Amount
	case slipWrongReceiver:
		res.UserError = "บัญชีผู้รับในสลิปไม่ตรงกับบัญชีของคลินิก กรุณาตรวจสอบและโอนใหม่อีกครั้ง"
	case slipWrongAmount:
		res.UserError = "ยอดโอนในสลิปน้อยกว่าค่ามัดจำที่กำหนด กรุณาโอนส่วนที่ขาดและส่งสลิปใหม่"
	case slipWrongDate:
		res.UserError = "วันเวลาโอนในสลิปไม่ถูกต้อง กรุณาติดต่อเจ้าหน้าที่"
	case slipDuplicate:
		res.UserError = "สลิปนี้ถูกใช้งานไปแล้ว กรุณาส่งสลิปใหม่"
	case slipNotFound, slipFake:
		res.UserError = "ตรวจสอบสลิปไม่ผ่าน ไม่พบรายการโอนในระบบธนาคาร กรุณาส่งสลิปที่ถูกต้อง"
	case slipBadQR, slipBadFile:
		res.UserError = "ไม่พบ QR Code บนสลิป กรุณาส่งรูปสลิปที่เห็น QR Code ชัดเจน"
	case slipBankError:
		res.UserError = "ระบบธนาคารขัดข้องชั่วคราว กรุณาส่งสลิปอีกครั้งในอีกสักครู่"
	default:
		res.UserError = "ระบบตรวจสลิปขัดข้องชั่วคราว ทีมงานจะตรวจสอบและติดต่อกลับโดยเร็ว"
	}
	return res
}

func downloadImage(ctx context.Context, url string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, "", err
	}
	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "image/") {
		ct = http.DetectContentType(b)
	}
	return b, ct, nil
}
