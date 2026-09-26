package duitku

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
)

// ErrInvalidSignature dikembalikan Callback saat signature notifikasi tidak
// cocok dengan yang dihitung dari merchant code + API key kita sendiri
// (indikasi payload dipalsukan atau API key tidak sinkron).
var ErrInvalidSignature = errors.New("duitku: invalid callback signature")

func md5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// inquirySignature: MD5(merchantCode + merchantOrderId + paymentAmount + apiKey),
// sesuai spesifikasi Duitku untuk "Request Transaction" (v2 Inquiry).
func (e *external) inquirySignature(merchantOrderId string, paymentAmount int64) string {
	return md5Hex(fmt.Sprintf("%s%s%d%s", e.merchantCode, merchantOrderId, paymentAmount, e.apiKey))
}

// transactionCheckSignature: MD5(merchantCode + merchantOrderId + apiKey).
func (e *external) transactionCheckSignature(merchantOrderId string) string {
	return md5Hex(fmt.Sprintf("%s%s%s", e.merchantCode, merchantOrderId, e.apiKey))
}

// callbackSignature: MD5(merchantCode + amount + merchantOrderId + apiKey),
// dipakai untuk memverifikasi notifikasi callback yang masuk.
func (e *external) callbackSignature(amount, merchantOrderId string) string {
	return md5Hex(fmt.Sprintf("%s%s%s%s", e.merchantCode, amount, merchantOrderId, e.apiKey))
}
