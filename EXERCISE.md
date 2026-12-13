<div dir="rtl" align="right" lang="fa">

<h1>تمرین دوم برنامه‌نویسی وب: HTTP و ارتباطات وب</h1>

<h2>سؤال اول: نسخه‌های HTTP و انتقال در نسخهٔ سوم</h2>

<h3>تفاوت‌های کلیدی نسخه‌ها</h3>

<table>
<thead><tr><th>نسخه</th><th>کلیدواژه‌ها و تفاوت اصلی</th></tr></thead>
<tbody>
<tr><td><span dir="ltr"><code>HTTP/0.9</code></span></td><td>بسیار ساده؛ فقط درخواست <span dir="ltr"><code>GET</code></span>؛ پاسخ بدون خط وضعیت و هدر، در کاربرد اولیه عمدتاً محتوای HTML؛ پایان پاسخ با بسته شدن اتصال.</td></tr>
<tr><td><span dir="ltr"><code>HTTP/1.0</code></span></td><td>اضافه شدن خط وضعیت، هدرها و روش‌هایی مانند <span dir="ltr"><code>HEAD</code></span> و <span dir="ltr"><code>POST</code></span>؛ معرفی نوع محتوا؛ اتصال معمولاً برای هر تبادل بسته می‌شود و اتصال پایدار رفتار پیش‌فرض نیست.</td></tr>
<tr><td><span dir="ltr"><code>HTTP/1.1</code></span></td><td>اتصال پایدار به‌صورت پیش‌فرض؛ الزام هدر <span dir="ltr"><code>Host</code></span>؛ انتقال <span dir="ltr"><code>chunked</code></span>؛ امکان <span dir="ltr"><code>pipelining</code></span> با پاسخ‌های مرتب، نه چندجریانی واقعی؛ مدیریت کارآمدتر اتصال و پیام.</td></tr>
<tr><td><span dir="ltr"><code>HTTP/2</code></span></td><td>قاب‌بندی دودویی؛ چندجریانی <span dir="ltr"><code>multiplexing</code></span> روی یک اتصال TCP؛ فشرده‌سازی هدر با <span dir="ltr"><code>HPACK</code></span>؛ کاهش گیرکردن درخواست‌ها پشت پاسخ قبلی در لایهٔ HTTP، اما باقی ماندن انسداد ناشی از گم شدن بسته در TCP.</td></tr>
<tr><td><span dir="ltr"><code>HTTP/3</code></span></td><td>انتقال روی <span dir="ltr"><code>QUIC/UDP</code></span>؛ جریان‌های مستقل در لایهٔ انتقال؛ فشرده‌سازی هدر با <span dir="ltr"><code>QPACK</code></span>؛ یکپارچگی با <span dir="ltr"><code>TLS 1.3</code></span>؛ برقراری سریع‌تر اتصال و پشتیبانی از مهاجرت مسیر اتصال.</td></tr>
</tbody>
</table>

<p>معنی روش‌ها و کدهای وضعیت در نسخه‌های جدید اساساً حفظ شده است؛ تفاوت اصلی نسخه‌های ۲ و ۳ در شیوهٔ قاب‌بندی، هم‌زمانی و انتقال داده است.</p>

<p><strong>منابع:</strong> <a href="https://datatracker.ietf.org/doc/html/rfc1945">HTTP/0.9 و HTTP/1.0</a>، <a href="https://www.rfc-editor.org/rfc/rfc9112.html">HTTP/1.1</a>، <a href="https://www.rfc-editor.org/rfc/rfc9113.html">HTTP/2</a>، <a href="https://www.rfc-editor.org/rfc/rfc9114.html">HTTP/3</a>.</p>

<h3>چرا HTTP/3 از UDP استفاده می‌کند؟</h3>

<p>دقیق‌تر این است که <span dir="ltr"><code>HTTP/3</code></span> روی <span dir="ltr"><code>QUIC</code></span> اجرا می‌شود و QUIC بسته‌هایش را روی UDP می‌فرستد. در HTTP/2، تمام جریان‌ها در یک جریان بایتی مرتب TCP قرار می‌گیرند؛ گم شدن یک بسته می‌تواند تحویل دادهٔ همهٔ آن‌ها را تا بازیابی بسته متوقف کند، حتی اگر بستهٔ گم‌شده به یکی از جریان‌ها مربوط باشد. QUIC ترتیب و قابلیت اطمینان را برای هر جریان جدا مدیریت می‌کند، پس گم شدن دادهٔ یک جریان، به‌خودی‌خود منتظر ماندن جریان مستقل دیگر برای همان داده را تحمیل نمی‌کند.</p>

<p>UDP امکان پیاده‌سازی این رفتار را بدون وابستگی به تحویل مرتبِ سراسری TCP فراهم می‌کند. خود QUIC ارسال مجدد دادهٔ ازدست‌رفته، کنترل ازدحام، کنترل جریان و امنیت را انجام می‌دهد؛ بنابراین استفاده از UDP به معنی کنار گذاشتن قابلیت اطمینان نیست. ترکیب برقراری اتصال و TLS، و در برخی اتصال‌های ازسرگرفته‌شده امکان <span dir="ltr"><code>0-RTT</code></span>، می‌تواند تأخیر آغاز را کمتر کند. البته جریان‌ها همچنان پهنای باند و کنترل ازدحام اتصال را به اشتراک می‌گذارند؛ حذف انسداد بین جریان‌ها به معنی بی‌اثر شدن هر نوع اتلاف یا ازدحام نیست.</p>

<p><strong>منابع:</strong> <a href="https://www.rfc-editor.org/rfc/rfc9000.html">QUIC، RFC 9000</a>، <a href="https://www.rfc-editor.org/rfc/rfc9114.html#section-1">نگاشت HTTP روی QUIC، RFC 9114</a>.</p>

<h2>سؤال دوم: ارتباط حالت‌دار و بدون حالت</h2>

<h3>آ- تعریف کوتاه</h3>

<p>در ارتباط <span dir="ltr"><code>stateful</code></span>، وضعیت تعامل‌های قبلی برای ادامهٔ تعامل نگه داشته می‌شود و تفسیر درخواست بعدی ممکن است به آن وابسته باشد. در ارتباط <span dir="ltr"><code>stateless</code></span>، هر درخواست اطلاعات لازم برای پردازش خود را به همراه دارد و سرور برای فهم آن به زمینهٔ ذخیره‌شدهٔ درخواست قبلی وابسته نیست. برای مثال، نشست ورود می‌تواند حالت کاربر را نگه دارد، درحالی‌که یک درخواست مستقل با اطلاعات احراز هویت خودش قابل پردازش است.</p>

<h3>ب- دستهٔ HTTP و مدیریت وضعیت در برنامهٔ وب</h3>

<p>HTTP ذاتاً <span dir="ltr"><code>stateless</code></span> است؛ خود پروتکل به‌طور خودکار به خاطر نمی‌سپارد که دو درخواست متعلق به یک کاربر واردشده هستند. برای ساختن رفتار حالت‌دار، برنامه معمولاً از <span dir="ltr"><code>Cookie</code></span> و نشست استفاده می‌کند: سرور یک شناسهٔ نشست را با هدر <span dir="ltr"><code>Set-Cookie</code></span> به مرورگر می‌دهد، مرورگر آن را در درخواست‌های بعدی با <span dir="ltr"><code>Cookie</code></span> می‌فرستد و برنامه با آن شناسه، اطلاعات نشست ذخیره‌شده در سرور را پیدا می‌کند. در روش دیگر، کلاینت توکنی مانند JWT را همراه هر درخواست می‌فرستد و سرور اعتبار آن را بررسی می‌کند؛ بسته به طراحی، این روش می‌تواند بدون نگهداری نشست جداگانه برای هر کاربر باشد. هیچ‌کدام ماهیت پایهٔ HTTP را عوض نمی‌کنند. همچنین باز ماندن یک اتصال TCP یا HTTP به‌تنهایی به معنی حالت‌دار شدن معنای درخواست‌ها نیست.</p>

<p><strong>منابع:</strong> <a href="https://www.rfc-editor.org/rfc/rfc9110.html#section-3.3">معنای HTTP، RFC 9110</a>، <a href="https://www.rfc-editor.org/rfc/rfc6265.html">سازوکار Cookie، RFC 6265</a>.</p>

<h2>سؤال سوم: دریافت رویداد و اعلان از سرور</h2>

<h3>آ- چالش مدل درخواست و پاسخ</h3>

<p>در تبادل عادی HTTP، کلاینت درخواست را آغاز می‌کند و سرور در پاسخ به آن داده می‌فرستد. اگر پس از پایان پاسخ رویداد تازه‌ای مثل پیام چت رخ دهد، سرور نمی‌تواند بدون سازوکار دیگری یک پاسخ تازه و نامرتبط برای مرورگر بفرستد. در نتیجه، اعلان فوری یا به درخواست‌های تکراری نیاز دارد، یا به ارتباطی که از قبل برای دریافت رویداد باز شده باشد، یا به یک مسیر تحویل جداگانه مانند webhook.</p>

<h3>ب- راهکارها</h3>

<p><strong>پرس‌وجوی دوره‌ای، <span dir="ltr"><code>Polling</code></span>:</strong> کلاینت در فاصله‌های مشخص از سرور می‌پرسد آیا رویداد جدیدی وجود دارد. روش ساده‌ای است، اما بسیاری از پاسخ‌ها ممکن است خالی باشند و تأخیر دریافت رویداد به فاصلهٔ پرس‌وجوها وابسته است. فاصلهٔ کوتاه‌تر، تأخیر کمتر و در مقابل تعداد درخواست و سربار بیشتری ایجاد می‌کند؛ برای بررسی‌هایی که به دریافت لحظه‌ای نیاز ندارند مناسب است.</p>

<p><strong>پرس‌وجوی طولانی، <span dir="ltr"><code>Long polling</code></span>:</strong> کلاینت درخواست می‌دهد و سرور پاسخ را تا رسیدن رویداد یا پایان مهلت نگه می‌دارد. پس از پاسخ، کلاینت درخواست بعدی را می‌فرستد. این روش معمولاً تأخیر را نسبت به پرس‌وجوی دوره‌ای کمتر می‌کند، ولی مدیریت درخواست‌های باز، مهلت‌ها و اتصال مجدد لازم است و هر تحویل همچنان در قالب پاسخ به درخواست کلاینت انجام می‌شود.</p>

<p><strong>منابع:</strong> <a href="https://www.rfc-editor.org/rfc/rfc6202.html">پرس‌وجوی طولانی و جریان‌دهی HTTP، RFC 6202</a>.</p>

<p><strong>رویدادهای ارسالی سرور، <span dir="ltr"><code>SSE</code></span>:</strong> مرورگر با <span dir="ltr"><code>EventSource</code></span> یک درخواست می‌دهد و سرور پاسخ را با نوع <span dir="ltr"><code>text/event-stream</code></span> باز نگه می‌دارد و رویدادهای متنی را در همان پاسخ می‌فرستد. برای اعلان یک‌طرفه از سرور به مرورگر مناسب است و سازوکار اتصال مجدد دارد. ارسال مستقل از مرورگر به سرور همچنان می‌تواند با درخواست‌های عادی انجام شود؛ SSE کانال دوطرفهٔ مستقل مانند WebSocket نیست.</p>

<p><strong><span dir="ltr"><code>WebSocket</code></span>:</strong> کلاینت ابتدا ارتباط را با دست‌دهی آغاز می‌کند؛ پس از برقراری، هر دو طرف می‌توانند روی اتصال باز پیام بفرستند و هر پیام سرور به یک درخواست HTTP جدید نیاز ندارد. برای چت تعاملی و ارتباط دوطرفه با تأخیر کم مناسب است، ولی نگهداری اتصال، تشخیص قطع شدن و اتصال مجدد باید مدیریت شود. آغاز ارتباط همچنان از سمت کلاینت است.</p>

<p><strong><span dir="ltr"><code>Webhook</code></span>:</strong> گیرنده یک نشانی قابل دسترسی برای دریافت رویداد معرفی می‌کند. وقتی رویداد رخ می‌دهد، سرویس تولیدکننده به آن نشانی یک درخواست HTTP، معمولاً POST، می‌فرستد. اینجا تولیدکنندهٔ رویداد در نقش کلاینت HTTP و گیرنده در نقش سرور است؛ پس الگوی HTTP نقض نشده است. این روش برای ارتباط سرویس با سرویس مناسب است و تحویل امن، تأیید اصالت پیام و رسیدگی به تکرار یا تلاش مجدد اهمیت دارند؛ مرورگر معمولی مستقیماً یک نشانی عمومی دریافت webhook ندارد.</p>

<p><strong><span dir="ltr"><code>Web Push</code></span>:</strong> برنامهٔ وب پس از ایجاد اشتراک و دریافت مجوزهای لازم، از سرویس پوش مرورگر برای تحویل رویداد به <span dir="ltr"><code>Service Worker</code></span> استفاده می‌کند. این روش برای اعلان‌هایی مناسب است که نباید صرفاً به باز بودن صفحه وابسته باشند. بر خلاف SSE و WebSocket صفحه، مسیر تحویل از طریق سرویس پوش فراهم می‌شود؛ زمان و امکان دریافت نیز به سیاست‌ها و شرایط مرورگر و دستگاه بستگی دارد.</p>

<p>برای چت دوطرفه معمولاً WebSocket، برای جریان اعلان یک‌طرفه در صفحه SSE، و برای تحویل رویداد بین دو سرویس webhook انتخاب قابل دفاعی است. انتخاب نهایی به دوطرفه بودن، نیاز به تأخیر کم، طول عمر اتصال و دسترس‌پذیری گیرنده وابسته است.</p>

<p><strong>منابع:</strong> <a href="https://html.spec.whatwg.org/multipage/server-sent-events.html">استاندارد SSE</a>، <a href="https://www.rfc-editor.org/rfc/rfc6455.html">WebSocket، RFC 6455</a>، <a href="https://docs.github.com/en/webhooks/about-webhooks">مستندات webhook گیت‌هاب</a>، <a href="https://w3c.github.io/push-api/">استاندارد Push API</a>.</p>

<h2>سؤال چهارم: اجزای نشانی داده‌شده</h2>

</div>

<div dir="ltr" align="left">

```text
ss://asghar:1234!!@ss.myproxy.com:1234#shadowSocks1
```

</div>

<div dir="rtl" align="right" lang="fa">

<h3>تجزیهٔ نحوی اجزا</h3>

<table>
<thead><tr><th>جزء</th><th>مقدار و توضیح</th></tr></thead>
<tbody>
<tr><td>طرح یا <span dir="ltr"><code>scheme</code></span></td><td><span dir="ltr"><code>ss</code></span>؛ نوع نشانی مرتبط با Shadowsocks.</td></tr>
<tr><td><span dir="ltr"><code>authority</code></span></td><td><span dir="ltr"><code>asghar:1234!!@ss.myproxy.com:1234</code></span>؛ بخش پس از <span dir="ltr"><code>//</code></span> تا پیش از fragment.</td></tr>
<tr><td>اطلاعات کاربر یا <span dir="ltr"><code>userinfo</code></span></td><td><span dir="ltr"><code>asghar:1234!!</code></span>؛ بخش قبل از <span dir="ltr"><code>@</code></span>.</td></tr>
<tr><td>نام کاربر در تجزیهٔ عمومی <span dir="ltr"><code>user:password</code></span></td><td><span dir="ltr"><code>asghar</code></span></td></tr>
<tr><td>گذرواژه در همین تجزیهٔ عمومی</td><td><span dir="ltr"><code>1234!!</code></span></td></tr>
<tr><td>میزبان یا <span dir="ltr"><code>host</code></span></td><td><span dir="ltr"><code>ss.myproxy.com</code></span></td></tr>
<tr><td>درگاه یا <span dir="ltr"><code>port</code></span></td><td><span dir="ltr"><code>1234</code></span>؛ عدد بعد از نام میزبان.</td></tr>
<tr><td>مسیر یا <span dir="ltr"><code>path</code></span></td><td>خالی؛ بعد از درگاه، مسیر نوشته نشده است.</td></tr>
<tr><td>پرس‌وجو یا <span dir="ltr"><code>query</code></span></td><td>وجود ندارد؛ نشانی علامت <span dir="ltr"><code>?</code></span> ندارد.</td></tr>
<tr><td>قطعه یا <span dir="ltr"><code>fragment</code></span></td><td><span dir="ltr"><code>shadowSocks1</code></span>؛ متن پس از <span dir="ltr"><code>#</code></span>.</td></tr>
</tbody>
</table>

<p>بنابراین <span dir="ltr"><code>1234!!</code></span> در بخش اطلاعات کاربر با درگاه <span dir="ltr"><code>1234</code></span> فرق دارد؛ جایگاه هرکدام در نشانی نقش آن را مشخص می‌کند.</p>

<p><strong>منابع:</strong> <a href="https://www.rfc-editor.org/rfc/rfc3986.html#section-3">نحو عمومی URI، RFC 3986</a>.</p>

<h3>تفاوت تجزیهٔ عمومی با معنای مخصوص Shadowsocks</h3>

<p>جدول بالا اجزای نحوی نشانی را در الگوی عمومی مشخص می‌کند. اما معنی <span dir="ltr"><code>userinfo</code></span> به طرح نشانی هم بستگی دارد: در قالب <span dir="ltr"><code>SIP002</code></span> برای Shadowsocks، این بخش معمولاً <span dir="ltr"><code>method:password</code></span> است و ممکن است کدگذاری هم شده باشد. بنابراین در تفسیر مخصوص این طرح، <span dir="ltr"><code>asghar</code></span> در جایگاه نام روش رمزنگاری قرار می‌گیرد، نه الزاماً نام یک حساب کاربری. از خود مثال نمی‌توان نتیجه گرفت این نام، روش رمزنگاری معتبری است یا نشانی واقعاً قابل اتصال است. <span dir="ltr"><code>shadowSocks1</code></span> هم برچسب نمایشی پروفایل است، نه جزئی از میزبان، درگاه یا گذرواژه.</p>

<p><strong>منابع:</strong> <a href="https://shadowsocks.org/doc/sip002.html">قالب رسمی URI در Shadowsocks، SIP002</a>.</p>

<h2>سؤال پنجم: کد وضعیت مناسب برای سناریوهای REST API</h2>

<p>انتخاب‌های زیر بر اساس معنای کدها هستند؛ هرجا صورت سؤال چند برداشت دارد، فرض انتخاب و گزینهٔ جایگزین مشخص شده است. مرجع کدها همان صفحهٔ MDN معرفی‌شده در تمرین است.</p>

<table>
<thead><tr><th>سناریو</th><th>کد پیشنهادی</th><th>دلیل انتخاب و گزینهٔ جایگزین</th></tr></thead>
<tbody>
<tr><td>۱. مشکل پایگاه داده و انجام نشدن ورود</td><td><span dir="ltr"><code>503 Service Unavailable</code></span></td><td>فرض می‌کنیم اختلال موقت است و سرویس فعلاً قابل ارائه نیست؛ در صورت امکان <span dir="ltr"><code>Retry-After</code></span> زمان تلاش مجدد را مشخص می‌کند. اگر مشکل یک خطای داخلی پیش‌بینی‌نشده باشد، <span dir="ltr"><code>500 Internal Server Error</code></span> هم مناسب است. خطای پایگاه داده را نباید خطای اعتبار کاربر معرفی کرد.</td></tr>
<tr><td>۲. نام کاربری ناموجود و ورود ناموفق</td><td><span dir="ltr"><code>401 Unauthorized</code></span></td><td>در چارچوب احراز هویت HTTP، اعتبار ارائه‌شده معتبر نیست؛ پاسخ ۴۰۱ باید <span dir="ltr"><code>WWW-Authenticate</code></span> مناسب داشته باشد. پیام عمومی «اطلاعات ورود نامعتبر است» از افشای وجود حساب جلوگیری می‌کند. اگر قرارداد یک نقطهٔ پایانی ورود مبتنی بر فرم/JSON از خطای عمومی اعتبارسنجی استفاده کند، <span dir="ltr"><code>400 Bad Request</code></span> نیز قابل دفاع است؛ ناموجود بودن کاربر به‌تنهایی به معنی ناموجود بودن نشانی ورود و لزوم ۴۰۴ نیست.</td></tr>
<tr><td>۳. انتقال وب‌سایت به دامنهٔ دیگر</td><td><span dir="ltr"><code>308 Permanent Redirect</code></span></td><td>با فرض انتقال دائمی، نشانی جدید در هدر <span dir="ltr"><code>Location</code></span> داده می‌شود و روش درخواست و بدنه حفظ می‌شوند؛ برای REST API مناسب است. <span dir="ltr"><code>301 Moved Permanently</code></span> نیز برای انتقال دائمی، به‌ویژه درخواست‌های GET، قابل استفاده است. اگر انتقال موقت باشد، <span dir="ltr"><code>307 Temporary Redirect</code></span> انتخاب متناسب‌تری است.</td></tr>
<tr><td>۴. عبور درخواست‌های همین کاربر از نرخ مجاز</td><td><span dir="ltr"><code>429 Too Many Requests</code></span></td><td>محدودیت نرخ برای این کاربر اعمال شده است؛ در صورت امکان <span dir="ltr"><code>Retry-After</code></span> مدت انتظار را اعلام می‌کند. این وضعیت با از دسترس خارج شدن عمومی سرور فرق دارد.</td></tr>
<tr><td>۵. تمدید موفق JWT و برگشت توکن فقط در هدر</td><td><span dir="ltr"><code>204 No Content</code></span></td><td>عملیات موفق است و با فرض نبودن بدنه، توکن تازه می‌تواند در هدر پاسخ قرار بگیرد. ۲۰۴ یعنی بدنه ندارد، نه اینکه هدر ندارد. اگر همراه توکن، نمایش JSON یا محتوای دیگری در بدنه برگردد، <span dir="ltr"><code>200 OK</code></span> مناسب است.</td></tr>
<tr><td>۶. رد درخواست به علت قرار داشتن IP در محدودهٔ ممنوع</td><td><span dir="ltr"><code>403 Forbidden</code></span></td><td>سرور درخواست را فهمیده ولی بر اساس سیاست دسترسی آن را رد می‌کند. صرف منع یک محدودهٔ IP، دلیل کافی برای <span dir="ltr"><code>451 Unavailable For Legal Reasons</code></span> نیست؛ ۴۵۱ زمانی مناسب است که دسترسی واقعاً به دلیل یک الزام حقوقی مسدود شده باشد.</td></tr>
</tbody>
</table>

<p><strong>منابع:</strong> <a href="https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status">کدهای وضعیت در MDN</a>، <a href="https://www.rfc-editor.org/rfc/rfc9110.html#section-15">معنای کدها، RFC 9110</a>، <a href="https://www.rfc-editor.org/rfc/rfc6585.html#section-4">۴۲۹ در RFC 6585</a>، <a href="https://www.rfc-editor.org/rfc/rfc7725.html#section-3">۴۵۱ در RFC 7725</a>.</p>

<h2>سؤال ششم: تشخیص نوع پراکسی</h2>

<h3>۱. دریافت بسته‌ها از سرور داخلی دانشگاه</h3>

<p>در برداشت مبتنی بر پراکسی، پاسخ مناسب <span dir="ltr"><code>Forward caching proxy</code></span> یا پراکسی روبه‌جلوی کش‌کننده است: کلاینت‌های دانشگاه درخواست بسته را از طریق سرور داخلی می‌فرستند، آن سرور بستهٔ موردنیاز را از مخزن اصلی می‌گیرد و نسخه‌ای برای درخواست‌های بعدی نگه می‌دارد. به این ترتیب دانلود تکراری و مصرف پهنای باند خارجی کمتر می‌شود. <span dir="ltr"><code>apt-cacher-ng</code></span> نمونه‌ای از این کاربرد است. البته اگر سرور دانشگاه یک نسخهٔ همگام‌شدهٔ مستقل از مخزن را ارائه کند و کلاینت مستقیماً همان مخزن را انتخاب کند، نام دقیق آن <span dir="ltr"><code>repository mirror</code></span> است؛ صرف داخلی بودن سرور، وجود پراکسی را ثابت نمی‌کند.</p>

<h3>۲. تقسیم درخواست‌ها بر اساس مبدأ جغرافیایی</h3>

<p>اگر مسیریابی در ورودی سرویس انجام شود، پاسخ <span dir="ltr"><code>Reverse proxy / geographic load balancer</code></span> است: پراکسی معکوس درخواست کاربران را می‌گیرد و بر اساس موقعیت برآوردشده از IP، آن را به سرور یا ناحیهٔ مناسب می‌فرستد. در اینجا واسط، نمایندهٔ سمت سرویس است، نه نمایندهٔ کلاینت برای رفتن به هر مقصدی. اگر انتخاب ناحیه فقط هنگام پاسخ DNS انجام شود، سازوکار مشخصاً <span dir="ltr"><code>GeoDNS</code></span> است و لازم نیست خودِ تصمیم‌گیرنده یک پراکسی HTTP باشد.</p>

<p><strong>منابع:</strong> <a href="https://packages.debian.org/stable/apt-cacher-ng">پراکسی کش‌کنندهٔ بسته‌ها در Debian</a>، <a href="https://nginx.org/en/docs/http/ngx_http_geo_module.html">تصمیم‌گیری بر اساس IP در NGINX</a>.</p>

<h3>۳. افزودن احراز هویت به سرویس قدیمی</h3>

<p>پاسخ <span dir="ltr"><code>Authentication reverse proxy</code></span> یا دروازهٔ احراز هویت در نقش پراکسی معکوس است. این واسط جلوی سرویس قدیمی قرار می‌گیرد، ابتدا هویت و مجوز کاربر را بررسی می‌کند و فقط درخواست مجاز را به سرویس اصلی می‌فرستد؛ در نتیجه بدون تغییر اساسی کد سرویس قدیمی، کنترل دسترسی اضافه می‌شود. برای مؤثر بودن این طراحی، دسترسی مستقیمِ قابل دور زدن به سرویس پشت واسط نباید در اختیار کاربران باشد. ماژول <span dir="ltr"><code>auth_request</code></span> در NGINX نمونه‌ای از تصمیم‌گیری بر اساس پاسخ یک سرویس احراز هویت است.</p>

<p><strong>تمایز اصلی:</strong> پراکسی روبه‌جلو از طرف کلاینت به مقصدهای بیرونی درخواست می‌فرستد؛ پراکسی معکوس در ورودی یک سرویس، درخواست کاربران را به سرورهای پشت آن می‌رساند. کش کردن، توزیع بار و احراز هویت قابلیت‌هایی هستند که با توجه به جایگاه و وظیفهٔ واسط به این نقش‌ها اضافه می‌شوند.</p>

<p><strong>منابع:</strong> <a href="https://www.rfc-editor.org/rfc/rfc9110.html#section-3.7">تعریف واسط‌ها در RFC 9110</a>، <a href="https://nginx.org/en/docs/http/ngx_http_auth_request_module.html">کنترل دسترسی با auth_request در NGINX</a>.</p>

<h2>استفاده از هوش مصنوعی</h2>

<p>از <span dir="ltr"><code>ChatGPT</code></span> برای توضیح و بررسی مباحث تخصصیِ انسداد جریان‌ها در HTTP/3 و QUIC، تفاوت SSE و WebSocket و webhook، تفسیر نشانی Shadowsocks و انتخاب کد وضعیت و نوع پراکسی در سناریوهای مبهم کمک گرفته شده است.</p>

</div>
