package tools

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/NebulousLabs/fastrand"
	"github.com/gin-gonic/gin"
	uuid "github.com/satori/go.uuid"
)

func NewUuid() string {
	id := uuid.NewV4()
	return id.String()
}
func Randstr(length int64) string {
	ele := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "0", "a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "v", "k",
		"l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z", "A", "B", "C", "D", "E", "F", "G",
		"H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}
	ele, _ = Random(ele)
	uuid := ""
	var i int64
	for i = 0; i < length; i++ {
		uuid += ele[fastrand.Intn(59)]
	}
	return uuid
}
func NoBySort(length int) string {
	ele := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}
	return ele[length%26]
}
func GetAddress(a1, a2, a3, add string) string {
	result := ""
	if len(a2) > 0 {
		result = result + a2 + add
	}
	if len(a1) > 0 {
		result = result + a1 + add
	}
	if len(a3) > 0 {
		result = result + a3 + add
	}
	if len(add) <= 0 || len(result) <= 0 {
		return result
	}
	return result[0 : len(result)-1]
}
func GetName(a1, a2, add string) string {
	result := ""
	if len(a1) > 0 {
		result = result + a1 + add
	}
	if len(a2) > 0 {
		result = result + a2 + add
	}
	if len(add) <= 0 || len(result) <= 0 {
		return result
	}
	return result[0 : len(result)-1]
}

// Truncate the first letter of each word
func SubFrist(name string, max int) string {
	arr := strings.Split(name, " ")
	dfname := ""
	for _, item := range arr {
		if len(item) > 0 && len(dfname) < max {
			dfname = dfname + strings.Split(item, "")[0]
		}
	}
	return dfname
}
func Random(strings []string) ([]string, error) {
	for i := len(strings) - 1; i > 0; i-- {
		num := fastrand.Intn(i + 1)
		strings[i], strings[num] = strings[num], strings[i]
	}

	str := make([]string, 0)
	for i := 0; i < len(strings); i++ {
		str = append(str, strings[i])
	}
	return str, nil
}

func In(target string, str_array []string) bool {
	for _, element := range str_array {
		if target == element {
			return true
		}
	}
	return false
}
func AddListStr(target string, str_array []string) []string {
	if len(str_array) == 0 {
		str_array = []string{}
	}
	if len(target) <= 0 {
		return str_array
	}
	for _, element := range str_array {
		if target == element {
			return str_array
		}
	}
	str_array = append(str_array, target)
	return str_array
}

// Generate a 4-digit verification code
func CreateCode() string {
	return fmt.Sprintf("%04v", rand.New(rand.NewSource(time.Now().UnixNano())).Int31n(10000))
}

// Check if a string is in an array
func StrIn(target string, str_array []string) bool {
	for _, element := range str_array {
		if target == element {
			return true
		}
	}
	return false
}
func SanStr(str, seed string) string {
	if len(str) == 0 {
		return seed
	}
	return str
}
func Sanmu(str, str2, str3 string) string {
	if str == str2 {
		return str
	}
	return str3
}
func SanInt(str, seed int) int {
	if str == 0 {
		return seed
	}
	return str
}
func GetGinInt(context *gin.Context, key string, df int) int {
	return int(GetGinInt64(context, key, int64(df)))
}
func GetGinInt64(context *gin.Context, key string, df int64) int64 {
	value, exist := context.GetPostForm(key)
	if exist && len(value) > 0 {
		i, _ := strconv.ParseInt(value, 0, 64)
		return i
	}
	return df
}
func GetGinFloat(context *gin.Context, key string, df float64) float64 {
	value, exist := context.GetPostForm(key)
	if exist && len(value) > 0 {
		f, _ := strconv.ParseFloat(value, 64)
		return f
	}
	return df
}
func GetGinStr(context *gin.Context, key string, df string) string {
	value, exist := context.GetPostForm(key)
	if exist {
		return value
	}
	return df
}

func ParseBoolForm(val string) *bool {
	switch val {
	case "true", "1", "on":
		b := true
		return &b
	case "false", "0", "off":
		b := false
		return &b
	default:
		return nil
	}
}
