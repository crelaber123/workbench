package bindmsg

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var fieldLabels = map[string]string{
	"id": "ID", "ID": "ID",
	"cursor": "游标", "Cursor": "游标",
	"username": "用户名", "Username": "用户名",
	"password": "密码", "Password": "密码",
	"oldPassword": "原密码", "OldPassword": "原密码",
	"newPassword": "新密码", "NewPassword": "新密码",
	"role": "角色", "Role": "角色",
	"status": "状态", "Status": "状态",
	"title": "标题", "Title": "标题",
	"body": "正文", "Body": "正文",
	"isTodo": "是否待办", "IsTodo": "是否待办",
	"isDone": "是否完成", "IsDone": "是否完成",
	"isPinned": "是否置顶", "IsPinned": "是否置顶",
	"folderId": "文件夹", "FolderID": "文件夹",
	"tagNames": "标签", "TagNames": "标签",
	"name": "名称", "Name": "名称",
	"parentId": "父级", "ParentID": "父级",
	"sort": "排序", "Sort": "排序",
	"q": "搜索关键词", "Q": "搜索关键词",
	"raw": "内容", "Raw": "内容",
	"source": "来源", "Source": "来源",
	"url": "链接", "URL": "链接",
	"summary": "摘要", "Summary": "摘要",
	"note": "备注", "Note": "备注",
	"isStarred": "是否标星", "IsStarred": "是否标星",
	"categoryId": "分类", "CategoryID": "分类",
	"tagIds": "标签", "TagIDs": "标签",
	"tagId": "标签", "TagID": "标签",
	"icon": "图标", "Icon": "图标",
	"freq": "频率", "Freq": "频率",
	"weekdays": "星期", "Weekdays": "星期",
	"target": "目标次数", "Target": "目标次数",
	"enabled": "启用", "Enabled": "启用",
	"day": "日期", "Day": "日期",
	"count": "次数", "Count": "次数",
	"month": "月份", "Month": "月份",
	"habitId": "习惯", "HabitID": "习惯",
	"days": "天数", "Days": "天数",
	"kind": "类型", "Kind": "类型",
	"amount": "金额", "Amount": "金额",
	"occurredOn": "发生日期", "OccurredOn": "发生日期",
	"eventOn": "纪念日日期", "EventOn": "纪念日日期",
	"cycle": "周期", "Cycle": "周期",
	"remindDays": "提前提醒天数", "RemindDays": "提前提醒天数",
	"soon": "临近天数", "Soon": "临近天数",
	"within": "范围天数", "Within": "范围天数",
	"mode": "模式", "Mode": "模式",
	"action": "操作", "Action": "操作",
	"value": "数值", "Value": "数值",
	"from": "源单位", "From": "源单位",
	"to": "目标单位", "To": "目标单位",
	"algo": "算法", "Algo": "算法",
	"length": "长度", "Length": "长度",
	"pattern": "正则", "Pattern": "正则",
	"flags": "标志", "Flags": "标志",
	"sides": "面数", "Sides": "面数",
	"choice": "选择", "Choice": "选择",
	"low": "下限", "Low": "下限",
	"high": "上限", "High": "上限",
	"guess": "猜测值", "Guess": "猜测值",
	"pairs": "对数", "Pairs": "对数",
	"date": "日期", "Date": "日期",
	"previous": "上一词", "Previous": "上一词",
	"word": "词语", "Word": "词语",
	"heightCm": "身高(cm)", "HeightCm": "身高(cm)",
	"weightKg": "体重(kg)", "WeightKg": "体重(kg)",
	"principal": "本金", "Principal": "本金",
	"annualRate": "年利率", "AnnualRate": "年利率",
	"years": "年限", "Years": "年限",
	"birthday": "生日", "Birthday": "生日",
	"zones": "时区", "Zones": "时区",
	"bill": "账单金额", "Bill": "账单金额",
	"tipPct": "小费比例", "TipPct": "小费比例",
	"people": "人数", "People": "人数",
	"intervalMin": "间隔(分钟)", "IntervalMin": "间隔(分钟)",
	"chain": "称谓链", "Chain": "称谓链",
	"u": "媒体地址", "U": "媒体地址",
}

// Format turns a bind/unmarshal/validation error into a Chinese message for clients.
func Format(err error) string {
	if err == nil {
		return "参数错误"
	}

	var ve validator.ValidationErrors
	if errors.As(err, &ve) && len(ve) > 0 {
		parts := make([]string, 0, len(ve))
		for _, fe := range ve {
			parts = append(parts, translateFieldError(fe))
		}
		return strings.Join(parts, "；")
	}

	var ute *json.UnmarshalTypeError
	if errors.As(err, &ute) {
		name := label(lastSegment(ute.Field))
		return fmt.Sprintf("%s须为%s，不能填写当前类型的值", name, typeCN(ute.Type))
	}

	var se *json.SyntaxError
	if errors.As(err, &se) {
		return "请求 JSON 格式不正确"
	}

	msg := err.Error()
	if strings.Contains(msg, "cannot unmarshal") {
		return parseCannotUnmarshal(msg)
	}
	if strings.Contains(msg, "strconv.") || strings.Contains(msg, "invalid syntax") {
		return "数字类字段格式不正确，请填写有效数字"
	}
	if strings.Contains(msg, "EOF") {
		return "请求体不能为空"
	}
	return "请求参数不正确"
}

func translateFieldError(fe validator.FieldError) string {
	name := label(fe.Field())
	switch fe.Tag() {
	case "required":
		return name + "不能为空"
	case "gt":
		return fmt.Sprintf("%s须大于 %s", name, fe.Param())
	case "gte":
		return fmt.Sprintf("%s须大于等于 %s", name, fe.Param())
	case "lt":
		return fmt.Sprintf("%s须小于 %s", name, fe.Param())
	case "lte":
		return fmt.Sprintf("%s须小于等于 %s", name, fe.Param())
	case "min":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("%s长度不能少于 %s", name, fe.Param())
		}
		return fmt.Sprintf("%s不能小于 %s", name, fe.Param())
	case "max":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("%s长度不能超过 %s", name, fe.Param())
		}
		return fmt.Sprintf("%s不能大于 %s", name, fe.Param())
	case "oneof":
		opts := strings.ReplaceAll(fe.Param(), " ", "、")
		return fmt.Sprintf("%s须为以下之一：%s", name, opts)
	case "email":
		return name + "须为有效邮箱"
	case "datetime", "len":
		return fmt.Sprintf("%s格式不正确", name)
	default:
		return fmt.Sprintf("%s校验未通过（%s）", name, fe.Tag())
	}
}

func label(field string) string {
	field = strings.TrimSpace(field)
	if field == "" {
		return "参数"
	}
	if v, ok := fieldLabels[field]; ok {
		return v
	}
	// json tag style often matches after lowercasing first letter
	if v, ok := fieldLabels[strings.ToLower(field[:1])+field[1:]]; ok {
		return v
	}
	return field
}

func lastSegment(field string) string {
	if i := strings.LastIndex(field, "."); i >= 0 {
		return field[i+1:]
	}
	return field
}

func typeCN(t reflect.Type) string {
	if t == nil {
		return "正确类型"
	}
	switch t.Kind() {
	case reflect.Bool:
		return "布尔值"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "整数"
	case reflect.Float32, reflect.Float64:
		return "数字"
	case reflect.String:
		return "字符串"
	case reflect.Slice, reflect.Array:
		return "数组"
	case reflect.Map, reflect.Struct:
		return "对象"
	default:
		return "正确类型"
	}
}

func parseCannotUnmarshal(msg string) string {
	// json: cannot unmarshal string into Go struct field X.y of type int64
	const marker = "Go struct field "
	i := strings.Index(msg, marker)
	if i < 0 {
		return "字段类型不正确，数字类字段不能填写文字"
	}
	rest := msg[i+len(marker):]
	fieldPart, typePart, ok := strings.Cut(rest, " of type ")
	if !ok {
		return "字段类型不正确，数字类字段不能填写文字"
	}
	field := lastSegment(strings.TrimSpace(fieldPart))
	typ := strings.TrimSpace(typePart)
	kind := "正确类型"
	switch {
	case strings.HasPrefix(typ, "int"), strings.HasPrefix(typ, "uint"):
		kind = "整数"
	case strings.HasPrefix(typ, "float"):
		kind = "数字"
	case typ == "bool":
		kind = "布尔值"
	case typ == "string":
		kind = "字符串"
	}
	return fmt.Sprintf("%s须为%s，不能填写当前类型的值", label(field), kind)
}
