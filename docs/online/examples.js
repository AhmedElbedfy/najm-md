// Written by internal/online/build.mjs from internal/online/examples.json.
export default {
 "headings": {
  "en": "# Meeting notes\n## Decisions\n### Budget\nWe keep last year's budget.",
  "ar": "# ملاحظات الاجتماع\n## القرارات\n### الميزانية\nنبقى على ميزانية العام الماضي."
 },
 "bold-italic": {
  "en": "This word is **bold**, this one is *italic*, and this one is ~~crossed out~~.",
  "ar": "هذه الكلمة **عريضة**، وهذه *مائلة*، وهذه ~~مشطوبة~~."
 },
 "paragraphs": {
  "en": "This is the first paragraph.\n\nThis is the second one.\\\nThis line starts below it.",
  "ar": "هذه الفقرة الأولى.\n\nوهذه الفقرة الثانية.\\\nوهذا سطر جديد تحتها."
 },
 "list": {
  "en": "- Bread\n- Fruit\n  - Apples\n  - Dates\n- Milk",
  "ar": "- خبز\n- فاكهة\n  - تفاح\n  - تمر\n- لبن"
 },
 "steps": {
  "en": "1. Turn it off\n2. Wait ten seconds\n3. Turn it on",
  "ar": "1. أطفئه\n2. انتظر عشر ثوانٍ\n3. شغّله"
 },
 "tasks": {
  "en": "- [x] Book the room\n- [ ] Send the invitation\n- [ ] Print the agenda",
  "ar": "- [x] احجز القاعة\n- [ ] أرسل الدعوة\n- [ ] اطبع جدول الأعمال"
 },
 "link": {
  "en": "Read more on [Najm's page](https://ahmedelbedfy.github.io/najm-md/).",
  "ar": "اقرأ المزيد في [صفحة نجم](https://ahmedelbedfy.github.io/najm-md/ar/)."
 },
 "table": {
  "en": "| Day | Topic |\n| --- | --- |\n| Sunday | Plan |\n| Monday | Build |\n| Tuesday | Test |",
  "ar": "| اليوم | الموضوع |\n| --- | --- |\n| الأحد | التخطيط |\n| الاثنين | البناء |\n| الثلاثاء | الاختبار |"
 },
 "quote": {
  "en": "> Measure twice, cut once.\n\n---\n\nThe text goes on under the line.",
  "ar": "> قِس مرتين واقطع مرة.\n\n---\n\nيستمر النص تحت الخط."
 },
 "code": {
  "en": "Type `ipconfig` and press Enter.\n\n```powershell\nping 192.0.2.1\nipconfig /all\n```",
  "ar": "اكتب `ipconfig` ثم اضغط Enter.\n\n```powershell\nping 192.0.2.1\nipconfig /all\n```"
 },
 "footnote": {
  "en": "The meeting moved to Sunday.[^1]\n\n[^1]: The room was taken on Monday.",
  "ar": "انتقل الاجتماع إلى يوم الأحد.[^1]\n\n[^1]: القاعة كانت محجوزة يوم الاثنين."
 },
 "first-diagram": {
  "en": "```mermaid\nflowchart LR\n  Home --> Work\n```",
  "ar": "```mermaid\nflowchart LR\n  A[\"البيت\"] --> B[\"العمل\"]\n```"
 },
 "flowchart": {
  "en": "```mermaid\nflowchart TD\n  A[\"Internet is down\"] --> B[\"Restart the router\"]\n  B --> C{\"Works now?\"}\n  C -->|yes| D[\"Done\"]\n  C -->|no| E[\"Call support\"]\n```",
  "ar": "```mermaid\nflowchart TD\n  A[\"الإنترنت مقطوع\"] --> B[\"أعد تشغيل الراوتر\"]\n  B --> C{\"هل عاد؟\"}\n  C -->|نعم| D[\"تم\"]\n  C -->|لا| E[\"اتصل بالدعم\"]\n```"
 },
 "network-map": {
  "en": "```mermaid\nflowchart TD\n  NET((\"Internet\")) --- FW[\"Firewall\"]\n  subgraph SITE[\"Branch office\"]\n    FW --- SW[\"Switch\"]\n    SW --- PC[\"Computers\"]\n    SW --- PR[\"Printers\"]\n  end\n```",
  "ar": "```mermaid\nflowchart TD\n  NET((\"الإنترنت\")) --- FW[\"جدار الحماية\"]\n  subgraph SITE[\"الفرع\"]\n    FW --- SW[\"السويتش\"]\n    SW --- PC[\"الأجهزة\"]\n    SW --- PR[\"الطابعات\"]\n  end\n```"
 },
 "sequence": {
  "en": "```mermaid\nsequenceDiagram\n  participant P as Laptop\n  participant S as Server\n  P->>S: May I have an address?\n  S-->>P: Take 192.0.2.50\n  P->>S: Thanks, I'll use it\n  S-->>P: It's yours\n```",
  "ar": "```mermaid\nsequenceDiagram\n  participant P as اللابتوب\n  participant S as الخادم\n  P->>S: أريد عنوانًا\n  S-->>P: خذ 192.0.2.50\n  P->>S: شكرًا، سأستخدمه\n  S-->>P: هو لك\n```"
 },
 "states": {
  "en": "```mermaid\nstateDiagram-v2\n  [*] --> Draft\n  Draft --> Review: send\n  Review --> Draft: needs changes\n  Review --> Done: approved\n```",
  "ar": "```mermaid\nstateDiagram-v2\n  state \"مسودة\" as Draft\n  state \"مراجعة\" as Review\n  state \"منتهٍ\" as Done\n  [*] --> Draft\n  Draft --> Review: أرسله\n  Review --> Draft: يحتاج تعديلًا\n  Review --> Done: تمت الموافقة\n```"
 },
 "plan": {
  "en": "```mermaid\ngantt\n  title Office move\n  dateFormat YYYY-MM-DD\n  axisFormat %d/%m\n  section Prepare\n  Pack the boxes :done, 2027-02-01, 4d\n  section Move\n  Move the desks :active, 2027-02-05, 3d\n  Connect the network :2027-02-08, 2d\n```",
  "ar": "```mermaid\ngantt\n  title نقل المكتب\n  dateFormat YYYY-MM-DD\n  axisFormat %d/%m\n  section التجهيز\n  تعبئة الصناديق :done, 2027-02-01, 4d\n  section النقل\n  نقل المكاتب :active, 2027-02-05, 3d\n  توصيل الشبكة :2027-02-08, 2d\n```"
 },
 "pie": {
  "en": "```mermaid\npie title Support tickets\n  \"Network\" : 42\n  \"Printers\" : 28\n  \"Passwords\" : 30\n```",
  "ar": "```mermaid\npie title طلبات الدعم\n  \"الشبكة\" : 42\n  \"الطابعات\" : 28\n  \"كلمات السر\" : 30\n```"
 }
};
