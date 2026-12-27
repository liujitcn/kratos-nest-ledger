package i18n

import "net/url"

// EncodeMessage 将任务日志编码为管理端可按当前语言渲染的消息标记。
func EncodeMessage(key string, params map[string]string) string {
	message := "__I18N__:" + key
	if len(params) == 0 {
		return message
	}
	values := make(url.Values, len(params))
	for name, value := range params {
		values.Set(name, value)
	}
	return message + "?" + values.Encode()
}
