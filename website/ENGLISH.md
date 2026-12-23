# FoodLink 英文站

英文页面与中文官网同属 `website`。中文站仍从 `/` 进入，英文首页为 `/en`。在 `website` 下运行 `npm run dev`，使用终端报告的本地地址加 `/en` 预览。

| 页面 | 英文路径 | 功能 |
| --- | --- | --- |
| 首页 | `/en` | 直接选图，浏览七份示例，查看常见问题 |
| 产品 | `/en/product` | 扫描流程和可调整份量的示例 |
| 关于 | `/en/about` | 食探团队和中英文产品关系 |
| 联系 | `/en/contact` | 沿用 `src/content/brand.ts` 的官方邮箱，发起邮件或复制地址 |
| 扫描 | `/en/calorie-scanner` | 选图或拖入照片，预览后主动分析 |
| 隐私 | `/en/privacy` | 英文网站的数据用途及联系方式 |

## 扫描与示例

浏览器将 JPG、PNG、WebP（最大 12 MB）重新编码为最长边 1440 像素的 JPEG。只有按下 **Analyze meal** 才会向 `POST /api/onboarding/try` 提交。沿用后端游客限额和 IP 限制，不使用开发者凭据。游客标识保存在浏览器的 `foodlink_guest_id`，照片和结果不存入浏览器持久化存储。关闭弹窗会中止等待，已经送达服务器的请求仍可能消耗额度。

本地 Vite 只代理上述识餐路径到开发 API。静态站沿用官网 API 域名选择逻辑，正式域名走正式 API，Pages 预览域名走开发 API。显式设置 `VITE_API_BASE_URL` 时会直连配置的服务，需要允许目标站点来源。照片识别请求英文食材名称，旧接口若仍返回中文会翻译常见食材，未知名称保留原文。

示例数据来自 `src/english/meals.ts` 的演示份量，和上传结果分开。示例不发起识别，不代表模型准确率。缺失营养素用横线显示。联系按钮调用访客本地邮件客户端，网站不代发邮件。

## 统计与转化

默认不加载统计脚本。下列配置须在网站构建时提供，均为公开标识，不能填私密令牌。

| 配置 | 用途 |
| --- | --- |
| `VITE_SITE_URL` | 官网根地址，默认 `https://healthymax.cn`，不附带 `/en` |
| `VITE_GA4_ID` | GA4 衡量 ID，形如 `G-XXXXXXXXXX` |
| `VITE_ADS_SCAN_CONVERSION` | Google Ads 转化 ID 和标签，形如 `AW-123456789/Label` |

配置任一有效统计标识后，英文站显示选择提示。访客同意后才加载 Google 标签，可以从页脚 Cookie settings 更改选择。GA4 事件为 `page_view`、`sample_open`、`scan_start`、`scan_complete`、`scan_error`、`email_click`。仅收到可展示的游客识别结果时发送 Ads 转化。事件不附加餐食图片、名称和营养数值。正式启用前核对 GA4 后台的浏览器历史变化自动统计设置，避免重复统计页面访问。避免同时把同一识餐事件的 GA4 导入和 Ads 原生转化设成主要目标。

参考 [Google 标签配置与事件](https://developers.google.com/tag-platform/gtagjs/configure) 和 [Google 同意设置](https://developers.google.com/tag-platform/security/guides/consent)。

## 发布检查

1. 网站原有 `npm run build` 会调用 `scripts/prerender-seo.mjs`，输出 `dist`。六个英文路径会分别生成带正文的 `index.html`。部署应保留这些子目录，并优先返回各自 HTML。仅使用根文件做统一回退会丢失初始英文正文和元信息。
2. 在目标域名直接打开六个地址并刷新，核对移动端、语言切换、邮件地址、隐私说明、分享预览和 `sitemap.xml`。首页、关于、隐私有双向语言标记。检查中文首页、开放平台和已有下载入口。
3. 在真实测试获得授权后，用不含个人信息的餐图走一次真实识别，核对英文名称、数值与每日限额。不要将示例或本地模拟数据作为线上成功凭据。
4. 使用目标市场网络检查首次访问和上传。配置统计后验证拒绝与同意两种路径，核对一次成功识别只计一次转化。正式参赛链接应在公网发布及回读成功后再提交。

## 图片来源

首页主图使用内置 ImageGen 生成，保留透明背景并转为 `public/images/meals/salmon-600.webp` 和 `public/images/meals/salmon-1060.webp` 两种尺寸。其余六张示例图取自仓库 `backend/data/standard-food-image-backfill/generated-priority-batch-2`。英文标识位于 `public/brand/foodlink.svg`。

<details>
<summary>主图生成提示词</summary>

Use case: ads-marketing. A photorealistic editorial food photograph for the homepage of FoodLink. One irresistible salmon, avocado and rice bowl as a clean, isolated cutout with TRUE transparent background. Square frame. Precise overhead camera looking straight down, with the ENTIRE circular off-white thin-rim speckled ceramic bowl visible, centered at the center of the image, filling 94% of image width with a tiny empty margin on all sides. No cast shadow outside the bowl. This is a beautiful real food photo, a single everyday lunch, generous textures in crisp focus and bright, natural, directional daylight from upper left with realistic shading. Hero is a thick glistening grilled orange salmon fillet with a golden seared top, distinct flakes, a few black & white sesame seeds and scallions, sitting diagonally in the CENTER-left; top right is a curved fan of five fresh bright green avocado slices, bottom right a patch of fluffy white jasmine rice clearly visible, lower left a few vivid halved red cherry tomatoes, top left edamame and a few leaves of mixed baby greens, with thin ribbons of purple cabbage along right edge. Fresh organic food styling, subtle irregularity, appetizing contrasts, great color and texture. No utensils, no props, no text or UI, no stickers, no table surface, no hands, no additional objects.

</details>
