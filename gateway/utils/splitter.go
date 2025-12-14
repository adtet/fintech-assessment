package utils

import (
	"fmt"
	"strings"
)


func AccPINSplitter(accPIN string) (accountNo, pin string, err error) {

	parts := strings.Split(accPIN, ".")

	if len(parts) != 2 {
		remarks := "failed to split accPIN"
		err = fmt.Errorf(remarks)
		return
	}

	accountNo = parts[0]
	pin = parts[1]

	return
}
