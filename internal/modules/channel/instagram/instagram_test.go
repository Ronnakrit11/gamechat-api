package instagram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestBaseURLForToken(t *testing.T) {
	if baseURLForToken("IGAAxyz") != InstagramGraphURL {
		t.Fatal("Instagram Login tokens must use graph.instagram.com")
	}
	if baseURLForToken("EAAGxyz") != GraphAPIURL {
		t.Fatal("Facebook Login tokens must use graph.facebook.com")
	}
}

func TestValidSignature(t *testing.T) {
	t.Setenv("INSTAGRAM_APP_SECRET", "s3cret")
	body := []byte(`{"object":"instagram"}`)
	mac := hmac.New(sha256.New, []byte("s3cret"))
	mac.Write(body)
	good := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if !validSignature(body, good) {
		t.Fatal("valid signature rejected")
	}
	if validSignature(body, "sha256=deadbeef") {
		t.Fatal("bad signature accepted")
	}
	if !validSignature(body, "") {
		t.Fatal("missing header must not be treated as a mismatch")
	}
}
