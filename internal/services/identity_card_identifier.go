package services

import (
	"FengHuoLun/internal/model"
	"strconv"
	"strings"
	"time"
)

var Weigth = [17]int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}

var CheckSumMap = [11]string{"1", "0", "X", "9", "8", "7", "6", "5", "4", "3", "2"}

var RegionMap = map[string]string{
	// 华北地区
	"110000": "北京市",
	"120000": "天津市",
	"130000": "河北省",
	"140000": "山西省",
	"150000": "内蒙古自治区",

	// 东北地区
	"210000": "辽宁省",
	"220000": "吉林省",
	"230000": "黑龙江省",

	// 华东地区
	"310000": "上海市",
	"320000": "江苏省",
	"330000": "浙江省",
	"340000": "安徽省",
	"350000": "福建省",
	"360000": "江西省",
	"370000": "山东省",

	// 华中地区
	"410000": "河南省",
	"420000": "湖北省",
	"430000": "湖南省",

	// 华南地区
	"440000": "广东省",
	"450000": "广西壮族自治区",
	"460000": "海南省",

	// 西南地区
	"500000": "重庆市",
	"510000": "四川省",
	"520000": "贵州省",
	"530000": "云南省",
	"540000": "西藏自治区",

	// 西北地区
	"610000": "陕西省",
	"620000": "甘肃省",
	"630000": "青海省",
	"640000": "宁夏回族自治区",
	"650000": "新疆维吾尔自治区",

	// 特别行政区
	"810000": "香港特别行政区",
	"820000": "澳门特别行政区",

	// 具体地区
	"350125": "福建省福州市永泰县",
	"130982": "河北省沧州市任丘市",
	"441721": "广东省阳江市阳西县",
	"210504": "辽宁省本溪市市辖区明山区",
	"231201": "黑龙江省绥化市市辖区",
	"362424": "江西省抚州地区南丰县",

	// 江西省地级市
	"360100": "江西省南昌市",
	"360200": "江西省景德镇市",
	"360300": "江西省萍乡市",
	"360400": "江西省九江市",
	"360500": "江西省新余市",
	"360600": "江西省鹰潭市",
	"360700": "江西省赣州市",
	"360800": "江西省吉安市",
	"360900": "江西省宜春市",
	"361000": "江西省抚州市",
	"361100": "江西省上饶市",

	"110101": "北京市东城区",
	"110102": "北京市西城区",
	"110105": "北京市朝阳区",
	"110108": "北京市海淀区",
	"310101": "上海市黄浦区",
	"310104": "上海市徐汇区",
	"440103": "广东省广州市荔湾区",
	"440106": "广东省广州市天河区",
}

func ValidateID(id string) bool {
	id = strings.ToUpper(id)

	if len(id) != 15 && len(id) != 18 {
		return false
	}

	if id[0] == '0' {
		return false
	}

	if !CheckBirthDate(id) {
		return false
	}

	if len(id) == 18 && !CheckChecksum(id) {
		return false
	}

	return true
}

func CheckBirthDate(id string) bool {
	var y, m, d int
	var err error

	if len(id) == 18 {
		y, err = strconv.Atoi(id[6:10])
		if err != nil {
			return false
		}

		m, err = strconv.Atoi(id[10:12])
		if err != nil {
			return false
		}

		d, err = strconv.Atoi(id[12:14])
		if err != nil {
			return false
		}
	} else {
		y, err = strconv.Atoi("19" + id[6:8])
		if err != nil {
			return false
		}

		m, err = strconv.Atoi(id[8:10])
		if err != nil {
			return false
		}

		d, err = strconv.Atoi(id[10:12])
		if err != nil {
			return false
		}
	}

	if m < 1 || m > 12 || d < 1 || d > 31 {
		return false
	}

	_ = time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	return err == nil
}

func CheckChecksum(id string) bool {
	sum := 0

	for i := 0; i < 17; i++ {
		digit, _ := strconv.Atoi(string(id[i]))
		sum += digit * Weigth[i]
	}

	remainder := sum % 11
	expected := CheckSumMap[remainder]

	return expected == string(id[17])
}

func GetGender(id string) model.Gender {
	var code int

	if len(id) == 18 {
		code, _ = strconv.Atoi(string(id[16]))
	} else {
		code, _ = strconv.Atoi(string(id[14]))
	}

	if code%2 == 1 {
		return model.MALE
	}

	return model.FEMALE
}

func GetBirthYear(id string) int {
	if len(id) == 18 {
		year, _ := strconv.Atoi(id[6:10])
		return year
	}

	year, _ := strconv.Atoi("19" + id[6:8])
	return year
}

func GetRegion(id string) string {
	if len(id) < 6 {
		return "无法提取地区码"
	}

	code := id[:6]

	if name, exists := RegionMap[code]; exists {
		return name
	}

	provinceCode := code[:2] + "0000"
	if name, exists := RegionMap[provinceCode]; exists {
		return name
	}

	return "未知地区"
}
