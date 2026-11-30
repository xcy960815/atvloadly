package i18n

import (
	"encoding/json"
	"io/fs"
	"sync"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

var (
	mu            sync.RWMutex
	i18nLocalizer *i18n.Localizer
)

// Init loads the Chinese message catalog used for server notifications.
func Init(localesFs fs.FS) {
	bundle := i18n.NewBundle(language.SimplifiedChinese)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	if _, err := bundle.LoadMessageFileFS(localesFs, "locales/zh_cn.json"); err != nil {
		panic(err)
	}

	prefs := []string{"zh-CN", "zh"}
	for _, tag := range bundle.LanguageTags() {
		prefs = append(prefs, tag.String())
	}

	mu.Lock()
	i18nLocalizer = i18n.NewLocalizer(bundle, prefs...)
	mu.Unlock()
}

func Localize(key string) string {
	mu.RLock()
	localizer := i18nLocalizer
	mu.RUnlock()
	return localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: key,
	})
}

func LocalizeF(key string, data map[string]any) string {
	mu.RLock()
	localizer := i18nLocalizer
	mu.RUnlock()
	return localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID:    key,
		TemplateData: data,
	})
}
