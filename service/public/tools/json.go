package tools

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// 判断是否是JSON
func IsJSONArray(str string) bool {
	str = strings.TrimSpace(str)
	return json.Valid([]byte(str))
}

// 获取两个JSON差异
func CheckJsonDiff(jsonStr1, jsonStr2 string) (string, error) {
	if jsonStr1 == "" {
		jsonStr1 = "{}"
	}
	if jsonStr2 == "" {
		jsonStr1 = "{}"
	}
	diff, err := CompareJSON(jsonStr1, jsonStr2)
	if err != nil {
		return "", err
	}

	data := ""
	for _, d := range diff {
		data += fmt.Sprintf("- 键值: %s\n", d.Path)
		data += fmt.Sprintf("- 前值: %v\n", d.Value1)
		data += fmt.Sprintf("- 现值: %v\n", d.Value2)
		data += "\n"
	}

	return data, err
}

// Difference 表示一个差异项
type Difference struct {
	Path   string
	Value1 interface{}
	Value2 interface{}
}

// CompareJSON 比较两个JSON字符串并返回差异
func CompareJSON(jsonStr1, jsonStr2 string) ([]Difference, error) {
	var data1, data2 any

	if err := json.Unmarshal([]byte(jsonStr1), &data1); err != nil {
		return nil, fmt.Errorf("error unmarshaling first JSON: %v", err)
	}

	if err := json.Unmarshal([]byte(jsonStr2), &data2); err != nil {
		return nil, fmt.Errorf("error unmarshaling second JSON: %v", err)
	}

	var diffs []Difference
	compareValues("", data1, data2, &diffs)

	return diffs, nil
}

// compareValues 递归比较两个值
func compareValues(path string, v1, v2 interface{}, diffs *[]Difference) {
	if reflect.DeepEqual(v1, v2) {
		return
	}

	switch val1 := v1.(type) {
	case map[string]interface{}:
		val2, ok := v2.(map[string]interface{})
		if !ok {
			*diffs = append(*diffs, Difference{
				Path:   path,
				Value1: v1,
				Value2: v2,
			})
			return
		}

		// 检查val2中有的key但val1中没有的
		for k, v := range val2 {
			if _, ok := val1[k]; !ok {
				*diffs = append(*diffs, Difference{
					Path:   buildPath(path, k),
					Value1: nil,
					Value2: v,
				})
			}
		}

		// 检查val1中的key
		for k, v := range val1 {
			if v2Val, ok := val2[k]; ok {
				compareValues(buildPath(path, k), v, v2Val, diffs)
			} else {
				*diffs = append(*diffs, Difference{
					Path:   buildPath(path, k),
					Value1: v,
					Value2: nil,
				})
			}
		}

	case []interface{}:
		val2, ok := v2.([]interface{})
		if !ok {
			*diffs = append(*diffs, Difference{
				Path:   path,
				Value1: v1,
				Value2: v2,
			})
			return
		}

		maxLen := len(val1)
		if len(val2) > maxLen {
			maxLen = len(val2)
		}

		for i := 0; i < maxLen; i++ {
			if i < len(val1) && i < len(val2) {
				compareValues(fmt.Sprintf("%s[%d]", path, i), val1[i], val2[i], diffs)
			} else if i < len(val1) {
				*diffs = append(*diffs, Difference{
					Path:   fmt.Sprintf("%s[%d]", path, i),
					Value1: val1[i],
					Value2: nil,
				})
			} else {
				*diffs = append(*diffs, Difference{
					Path:   fmt.Sprintf("%s[%d]", path, i),
					Value1: nil,
					Value2: val2[i],
				})
			}
		}
	case float64:
		v1String := strconv.FormatFloat(val1, 'f', -1, 64)
		switch val12 := v2.(type) {
		case float64:
			v2String := strconv.FormatFloat(val12, 'f', -1, 64)
			*diffs = append(*diffs, Difference{
				Path:   path,
				Value1: v1String,
				Value2: v2String,
			})
		default:
			*diffs = append(*diffs, Difference{
				Path:   path,
				Value1: v1String,
				Value2: v2,
			})
		}

	default:
		*diffs = append(*diffs, Difference{
			Path:   path,
			Value1: v1,
			Value2: v2,
		})
	}
}

func buildPath(base, key string) string {
	if base == "" {
		return key
	}
	return base + "/" + key
}
