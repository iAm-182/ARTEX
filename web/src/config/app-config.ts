import packageJson from "../../package.json";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: "ARTEX",
  version: packageJson.version,
  copyright: `© ${currentYear}, ARTEX.`,
  meta: {
    title: "ARTEX — platform kendali kendalikan Pengujian Penetrasi utama sendiri",
    description: "LLM 驱动的自主渗透测试系统控制台",
  },
};
