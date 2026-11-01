<div dir="rtl" align="right" lang="fa">

<h1>تمرین دوم برنامه‌نویسی وب - بخش عملی HTTP</h1>

<p>موضوع: افزودن احراز هویت JWT به یک سرویس قدیمی با پراکسی معکوس.</p>

<h2>۱. چگونه سرویس را فقط در شبکهٔ داخلی اجرا کنیم؟</h2>

<p>باید هم نشانی گوش‌دادن سرویس و هم مسیر دسترسی به آن محدود شود. اگر سرویس و پراکسی روی یک میزبان باشند، سرویس قدیمی را روی <span dir="ltr"><code>127.0.0.1:8081</code></span> اجرا می‌کنیم تا از شبکه مستقیماً قابل دسترس نباشد. اگر روی دو میزبان جدا هستند، سرویس باید به IP خصوصی کارت شبکهٔ داخلی متصل شود و فایروال نیز فقط اتصال پراکسی یا میزبان‌های مجاز داخلی را به پورت ۸۰۸۱ بپذیرد. برای این پورت نباید روی روتر انتقال پورت به اینترنت تعریف شود.</p>

<p>خصوصی بودن IP به‌تنهایی کنترل دسترسی نیست؛ اگر مسیریابی یا NAT اجازه بدهد، ممکن است یک سرویس با IP خصوصی هم از مسیر دیگری در دسترس باشد. همچنین گوش‌دادن روی <span dir="ltr"><code>0.0.0.0</code></span> یعنی همهٔ رابط‌های همان فضای شبکه؛ در اجرای مستقیم روی میزبان، این مقدار به‌تنهایی سرویس را داخلی نمی‌کند.</p>

<p>در پیاده‌سازی این تمرین، دو کانتینر داریم. سرویس <span dir="ltr"><code>legacy</code></span> روی پورت ۸۰۸۱ گوش می‌دهد و فقط به شبکهٔ <span dir="ltr"><code>backend</code></span> با تنظیم <span dir="ltr"><code>internal: true</code></span> متصل است. برای آن هیچ <span dir="ltr"><code>ports</code></span> تعریف نمی‌شود. فقط پراکسی پورت ۸۰ میزبان را به پورت ۸۰۸۰ خودش نگاشت می‌کند و از شبکهٔ مشترک به <span dir="ltr"><code>http://legacy:8081</code></span> می‌رسد. بنابراین درخواست بیرونی باید از پراکسی و بررسی JWT عبور کند. مدیر میزبان Docker همچنان یک عضو قابل اعتماد است و به کانتینرها دسترسی مدیریتی دارد.</p>

<p>برای آزمایش محلی، پورت ۸۰ پراکسی فقط روی <span dir="ltr"><code>127.0.0.1</code></span> میزبان منتشر می‌شود. در یک میزبان ورودی واقعی می‌توان IP رابط ورودی را جایگزین کرد؛ پورت ۸۰۸۱ سرویس قدیمی همچنان منتشر نمی‌شود.</p>

<p><strong>منبع:</strong> <a href="https://docs.docker.com/compose/how-tos/networking/">شبکه‌ها و تفاوت پورت میزبان و کانتینر در Docker Compose</a>، <a href="https://docs.docker.com/reference/compose-file/networks/#internal">شبکهٔ داخلی Compose</a>.</p>

<h2>۲. فلسفهٔ TLS Termination چیست؟</h2>

<p>در این روش، اتصال HTTPS کاربر در ورودی، مثلاً روی پراکسی معکوس، خاتمه می‌یابد. پراکسی گواهی و کلید خصوصی را در اختیار دارد، دست‌دهی TLS را انجام می‌دهد و پس از رمزگشایی درخواست می‌تواند هدر Authorization و JWT را بررسی کند. سپس یک اتصال جداگانه به سرویس قدیمی برقرار می‌کند. در نتیجه سرویس قدیمی برای استفاده از HTTPS بیرونی به تغییر کد یا مدیریت گواهی نیاز ندارد و تمدید گواهی و سیاست TLS در ورودی متمرکز می‌شود.</p>

<p>JWT و TLS مسئله‌های متفاوتی را حل می‌کنند: امضای JWT از تغییر محتوای توکن بدون داشتن کلید جلوگیری می‌کند و در این تمرین هویت درخواست را مشخص می‌کند؛ TLS دادهٔ در حال انتقال را در برابر شنود و دست‌کاری محافظت می‌کند و هویت سرور را با گواهی بررسی می‌کند. JWT معمولی رمزگذاری نشده است؛ دانستن یک توکن معتبرِ Bearer برای استفاده از آن کافی است، پس نباید آن را روی اینترنت به‌صورت HTTP ساده فرستاد.</p>

<p>بعد از خاتمهٔ TLS، ارتباط پراکسی تا سرویس داخلی لزوماً رمزگذاری‌شده نیست. HTTP داخلی فقط وقتی قابل قبول است که آن مسیر واقعاً در یک محدودهٔ مورد اعتماد و محدود باشد. اگر شبکهٔ داخلی هم قابل اعتماد نباشد، پراکسی باید اتصال HTTPS جداگانه‌ای به سرویس برقرار کند و گواهی آن را بررسی کند؛ برای احراز هویت دوطرفه می‌توان از mTLS استفاده کرد. وجود TLS در ورودی به‌تنهایی معادل رمزگذاری سرتاسر مسیر نیست.</p>

<p>در این تمرین، نگاشت پورت ۸۰ برای نمایش رفتار درخواستیِ صورت سؤال است و اجرای پیش‌فرض به میزبان محلی محدود شده است. اجرای پایهٔ برنامه HTTPS پیاده‌سازی نمی‌کند. در انتشار اینترنتی واقعی، HTTPS روی ۴۴۳ در ورودی لازم است؛ پورت ۸۰ می‌تواند به آن هدایت شود و هدرهای مربوط به پروتکل نیز فقط از پراکسی مورد اعتماد پذیرفته شوند.</p>

<p><strong>منابع:</strong> <a href="https://nginx.org/en/docs/http/configuring_https_servers.html">پیکربندی HTTPS در NGINX</a>، <a href="https://www.rfc-editor.org/rfc/rfc8446.html">TLS 1.3، RFC 8446</a>، <a href="https://www.rfc-editor.org/rfc/rfc7519.html">ساختار JWT، RFC 7519</a>.</p>

<h2>۳. پیاده‌سازی پراکسی احراز هویت برای go-httpbin</h2>

<p>پراکسی با Go نوشته شده و از <span dir="ltr"><code>net/http/httputil.ReverseProxy</code></span> و کتابخانهٔ <span dir="ltr"><code>golang-jwt/jwt/v5</code></span> استفاده می‌کند. مقصد از تنظیم سرور خوانده می‌شود و کاربر نمی‌تواند مقصد درخواست را عوض کند. سرویس آزمایشی همان پروژهٔ خواسته‌شده، <span dir="ltr"><code>ghcr.io/mccutchen/go-httpbin:2.26.0</code></span> است.</p>

<h3>مسیر درخواست</h3>

</div>

<div dir="ltr" align="left">

```text
client -> 127.0.0.1:80 -> proxy:8080 -> legacy:8081
                            |
                       verify JWT
                     invalid -> 401
```

</div>

<div dir="rtl" align="right" lang="fa">

<p>تمام مسیرها به هدر <span dir="ltr"><code>Authorization: Bearer &lt;token&gt;</code></span> نیاز دارند. الگوریتم فقط HS256 است؛ امضا، وجود و اعتبار <span dir="ltr"><code>exp</code></span>، مقدار <span dir="ltr"><code>iss=web-programming</code></span>، مقدار <span dir="ltr"><code>aud=go-httpbin</code></span> و غیرخالی بودن <span dir="ltr"><code>sub</code></span> بررسی می‌شوند. اگر <span dir="ltr"><code>nbf</code></span> یا <span dir="ltr"><code>iat</code></span> وجود داشته باشند، معتبر بودن زمانشان هم بررسی می‌شود. توکن منقضی، بدون امضا، با الگوریتم دیگر یا کلید نادرست رد می‌شود.</p>

<p>درخواست نامعتبر با ۴۰۱ و هدر <span dir="ltr"><code>WWW-Authenticate</code></span> پاسخ می‌گیرد و به سرویس قدیمی نمی‌رسد. درخواست معتبر با همان روش، مسیر، پارامترها و بدنه ارسال می‌شود. هدر Authorization پیش از ارسال حذف می‌شود تا httpbin توکن را بازتاب ندهد. هدر <span dir="ltr"><code>X-Authenticated-User</code></span> از subject معتبر ساخته می‌شود و مقدار فرستاده‌شده توسط کلاینت جایگزین می‌شود. هدرهای forwarding نیز بازسازی می‌شوند. در صورت قطع بودن سرویس قدیمی، پراکسی ۵۰۲ برمی‌گرداند.</p>

<h3>راه‌اندازی</h3>

<p>Docker Desktop یا Docker Engine همراه Compose لازم است. فرمان‌های زیر را از پوشهٔ همین بخش اجرا کنید. ساخت برنامه در Docker انجام می‌شود و برای اجرای این مسیر به نصب Go روی میزبان نیازی نیست.</p>

</div>

<div dir="ltr" align="left">

```sh
cd "02-http exercise/practical"
sh scripts/init-key.sh
docker compose up -d --build
TOKEN="$(docker compose exec -T proxy /app/token -key-file /run/secrets/jwt_key -subject student)"
curl -i http://127.0.0.1/get
curl -i -H "Authorization: Bearer $TOKEN" 'http://127.0.0.1/get?a=1&a=2'
curl -i -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  --data '{"message":"hello"}' http://127.0.0.1/anything
```

</div>

<div dir="rtl" align="right" lang="fa">

<p>درخواست اول باید ۴۰۱ و دو درخواست بعدی باید ۲۰۰ بدهند. ابزار token به‌صورت محلی و با دسترسی به کلید، توکن کوتاه‌عمر ۱۵ دقیقه‌ای می‌سازد؛ یک endpoint ورود عمومی یا سامانهٔ مدیریت کاربر نیست. گزینهٔ <span dir="ltr"><code>-ttl</code></span> عمر توکن را تا حداکثر یک ساعت تغییر می‌دهد. کلید تصادفی در <span dir="ltr"><code>.secrets/jwt.key</code></span> قرار می‌گیرد؛ این پوشه از Git و Docker build context کنار گذاشته شده و فایل به‌صورت secret فقط در کانتینر پراکسی در دسترس است. دسترسی خود پوشه روی میزبان محدود است. اجرای دوبارهٔ init-key کلید موجود را عوض نمی‌کند.</p>

<p>اگر پورت ۸۰ مشغول بود، با فرمان زیر از ۸۰۸۰ استفاده کنید؛ در این حالت نشانی curl نیز باید پورت ۸۰۸۰ داشته باشد. متغیر <span dir="ltr"><code>PROXY_BIND_IP</code></span> برای انتخاب IP رابط ورودی است و پیش‌فرض آن فقط localhost است.</p>

</div>

<div dir="ltr" align="left">

```sh
PROXY_PORT=8080 docker compose up -d --build
docker compose down
```

</div>

<div dir="rtl" align="right" lang="fa">

<p>فایل‌های <a href="main.go">main.go</a> و <a href="proxy.go">proxy.go</a> راه‌اندازی و انتقال درخواست را انجام می‌دهند؛ <a href="internal/token/token.go">internal/token/token.go</a> مسئول صدور و اعتبارسنجی JWT است؛ <a href="compose.yaml">compose.yaml</a> شبکه و پورت‌ها را تعریف می‌کند.</p>

<p><strong>منابع:</strong> <a href="https://github.com/mccutchen/go-httpbin">پروژهٔ go-httpbin</a>، <a href="https://pkg.go.dev/net/http/httputil#ReverseProxy">ReverseProxy در Go</a>، <a href="https://golang-jwt.github.io/jwt/usage/parse/">گزینه‌های اعتبارسنجی JWT</a>.</p>

<h3>آزمون‌ها</h3>

<p>آزمون‌های Go بررسی می‌کنند که توکن نامعتبر پیش از رسیدن به سرویس رد شود؛ حالت‌های انقضا، نبودن exp، صادرکننده و مخاطب نادرست یا غایب، نبودن subject، زمان آینده، امضای نادرست و الگوریتم نامجاز پوشش داده شده‌اند. آزمون انتقال درخواست نیز حفظ روش، بدنه، پارامتر تکراری، وضعیت و هدر پاسخ را بررسی می‌کند. برای اجرای آن‌ها Go 1.23 یا جدیدتر کافی است.</p>

</div>

<div dir="ltr" align="left">

```sh
go test -race ./...
go vet ./...
python3 scripts/smoke.py
```

</div>

<div dir="rtl" align="right" lang="fa">

<p>دو فرمان اول مستقل از Docker هستند. اسکریپت smoke به دو سرویس روشن و کلید ساخته‌شده نیاز دارد و فقط با کتابخانهٔ استاندارد Python 3 اجرا می‌شود. اگر پورت را عوض کرده‌اید، نشانی را هم مشخص کنید:</p>

</div>

<div dir="ltr" align="left">

```sh
PROXY_URL=http://127.0.0.1:8080 python3 scripts/smoke.py
docker compose ps
docker compose port legacy 8081
```

</div>

<div dir="rtl" align="right" lang="fa">

<p>نباید برای پورت legacy نگاشت میزبان دیده شود. آزمایش یکپارچه، پاسخ ۴۰۱ برای نبودن یا نامعتبر بودن توکن، پاسخ ۲۰۰ برای GET و POST معتبر و حفظ وضعیت ۴۱۸ سرویس قدیمی را بررسی می‌کند. همچنین نبودن توکن در هدرهای بازتابی httpbin و جایگزینی هدر هویت جعلی بررسی می‌شود.</p>

<h2>استفاده از ابزار هوش مصنوعی</h2>

<p>از ChatGPT در طراحی جداسازی شبکهٔ Compose، نوشتن و بررسی اعتبارسنجی امضا و claimهای JWT، انتقال درخواست با ReverseProxy، ابزار صدور توکن و آزمون‌های توکن منقضی، امضای نادرست و هدر هویت جعلی کمک گرفته شده است.</p>

</div>
