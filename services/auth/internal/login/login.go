package login

import (
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/mxbillx/audio-approve/pkg/mail"
)

// codeAlphabet — код состоит из codeLen цифр, 000000 включительно.
const codeLen = 6

// codesTotal — число возможных кодов.
var codesTotal = big.NewInt(1_000_000)

// newCode генерирует код из 6 цифр. rand.Int равномерно выбирает из
// диапазона целиком — без смещения, которое даёт взятие по модулю степени 10.
func newCode() (string, error) {
	n, err := rand.Int(rand.Reader, codesTotal)
	if err != nil {
		return "", fmt.Errorf("generate code: %w", err)
	}
	return fmt.Sprintf("%0*d", codeLen, n.Int64()), nil
}

// validCode сообщает, что код имеет ожидаемую форму: ровно 6 цифр.
func validCode(code string) bool {
	if len(code) != codeLen {
		return false
	}
	for _, c := range code {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// codeMessage — письмо с кодом входа.
func codeMessage(to, code string) mail.Message {
	return mail.Message{
		To:      to,
		Subject: "Код входа — AudioApprove",
		Text: fmt.Sprintf("Ваш код входа: %s\n\nОн действует %d минут. Если вы не запрашивали код, просто проигнорируйте это письмо.",
			code, int(CodeTTL.Minutes())),
	}
}
