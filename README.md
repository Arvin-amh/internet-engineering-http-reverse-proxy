<div dir="rtl" align="right" lang="fa">

<h1>تمرین دوم برنامه‌نویسی وب: HTTP و ارتباطات وب</h1>

<h2>سؤال اول: نسخه‌های HTTP و انتقال در نسخهٔ سوم</h2>

<h3>الف) تفاوت‌های کلیدی نسخه‌ها</h3>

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

<h3>ب) چرا HTTP/3 از UDP استفاده می‌کند؟</h3>

<p>دقیق‌تر این است که <span dir="ltr"><code>HTTP/3</code></span> روی <span dir="ltr"><code>QUIC</code></span> اجرا می‌شود و QUIC بسته‌هایش را روی UDP می‌فرستد. در HTTP/2، تمام جریان‌ها در یک جریان بایتی مرتب TCP قرار می‌گیرند؛ گم شدن یک بسته می‌تواند تحویل دادهٔ همهٔ آن‌ها را تا بازیابی بسته متوقف کند، حتی اگر بستهٔ گم‌شده به یکی از جریان‌ها مربوط باشد. QUIC ترتیب و قابلیت اطمینان را برای هر جریان جدا مدیریت می‌کند، پس گم شدن دادهٔ یک جریان، به‌خودی‌خود منتظر ماندن جریان مستقل دیگر برای همان داده را تحمیل نمی‌کند.</p>

<p>UDP امکان پیاده‌سازی این رفتار را بدون وابستگی به تحویل مرتبِ سراسری TCP فراهم می‌کند. خود QUIC ارسال مجدد دادهٔ ازدست‌رفته، کنترل ازدحام، کنترل جریان و امنیت را انجام می‌دهد؛ بنابراین استفاده از UDP به معنی کنار گذاشتن قابلیت اطمینان نیست. ترکیب برقراری اتصال و TLS، و در برخی اتصال‌های ازسرگرفته‌شده امکان <span dir="ltr"><code>0-RTT</code></span>، می‌تواند تأخیر آغاز را کمتر کند. البته جریان‌ها همچنان پهنای باند و کنترل ازدحام اتصال را به اشتراک می‌گذارند؛ حذف انسداد بین جریان‌ها به معنی بی‌اثر شدن هر نوع اتلاف یا ازدحام نیست.</p>

<p><strong>منابع:</strong> <a href="https://www.rfc-editor.org/rfc/rfc9000.html">QUIC، RFC 9000</a>، <a href="https://www.rfc-editor.org/rfc/rfc9114.html#section-1">نگاشت HTTP روی QUIC، RFC 9114</a>.</p>

<h2>استفاده از هوش مصنوعی</h2>

<p>از <span dir="ltr"><code>ChatGPT</code></span> برای توضیح و بررسی مباحث تخصصیِ انسداد جریان‌ها در HTTP/3 و QUIC، تفاوت SSE و WebSocket و webhook، تفسیر نشانی Shadowsocks و انتخاب کد وضعیت و نوع پراکسی در سناریوهای مبهم کمک گرفته شده است.</p>

</div>
