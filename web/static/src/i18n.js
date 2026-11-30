import i18next from "i18next";
import zh_cn from "@locales/zh_cn.json";

i18next.init({
  lng: "zh-CN",
  fallbackLng: "zh-CN",
  // Translations are rendered as text (Vue interpolation, toasts), which
  // escapes them already: escaping here would show entities like &#39;.
  interpolation: {
    escapeValue: false,
  },
  resources: {
    "zh-CN": {
      translation: zh_cn,
    },
  },
});

export default i18next;
