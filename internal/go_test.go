package internal

import (
	"encoding/base64"
	"fmt"
	"testing"
)

func TestName(t *testing.T) {
	str := "5Yqg5YWlR1ZB5Lqk5rWB576k"
	decodeBytes, err := base64.StdEncoding.DecodeString(str)
	fmt.Println(decodeBytes, err)
}
