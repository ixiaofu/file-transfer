# FileTransfer 界面概念图

使用内置 ImageGen 工具生成。

## device-flow.png

Use case: ui-mockup. Generate one beautiful high fidelity Windows desktop file transfer utility screenshot in Simplified Chinese. Landscape 16:10. Fill the whole image with the actual app window, straight on, edge to edge, no surrounding wallpaper, no physical computer frame, no browser UI, no poster text. Design direction: obsidian dark mode with luminous turquoise, ice blue and a hint of violet, elegant restrained futuristic spatial computing. A distinctive flow of light is the heart of the app. Premium product design, high legibility. 
Slim integrated title bar, left abstract double folded cyan ribbon mark and 'FileTransfer', small green dot '在线', on right line-icon add device button '添加设备', settings gear and Windows minimize maximize close. No sidebar, no boxy dashboard, no statistics cards.
Upper 56% is an immersive yet functional transfer scene on continuous graphite/navy background with very subtle perspective dotted grid fading into darkness. Two carefully crafted small 3D hardware illustrations, a sleek open dark laptop on the left and a graphite upright tablet to the right, both in slightly angled perspective with abstract aquamarine and periwinkle screens, hovering over precise thin elliptical illuminated rings. Between devices, a delicate horizontal flowing ribbon made of hundreds of luminous hairline cyan and violet fiber optic particles going left to right, a few tiny direction chevrons. Centered ABOVE that stream in large elegant condensed white numerals '86.5' smaller unit 'MB/s', subtle caption '正在发送'. Below left device '本机 · Windows' with '192.168.1.8' beneath, below right 'iPad Pro' and a small down-chevron selector with '192.168.1.21' beneath. Centered underneath the ribbon a solid turquoise primary button with a plus and '发送文件' alongside secondary dark frosted folder button '发送文件夹'. 
Lower third is a beautifully aligned integrated, slightly lighter smoky surface with header '传输队列  2' at left and '历史记录' chevron at right. Two spacious file rows with exquisite small artwork: landscape film thumbnail '冰岛航拍.mov' and blue 3D folder '设计素材'. First row '2.72 GB / 4.00 GB', slim cyan progress line filled to '68%', circular pause and ellipsis buttons. Second row '1.25 GB' and '等待中' with ellipsis. Crisp modern Chinese Microsoft YaHei typography, balanced spacing, clean simple polished vector icons. Keep text exact, no filler. No fantasy HUD ornaments, hexagons, stars or clutter. Should look like a real usable app.

## 暗夜流光 · 功能设计图

使用内置 ImageGen，以 device-flow.png 为参考。每张图的提示词由通用部分和对应页面部分依次拼接。

### 通用部分与布局

#### 二级页面的返回按钮与标题

设备管理、任务详情、历史记录、本机设置以及后续二级页面全部复用 [03-resume.png](03-resume.png) 左上角的导航样式。主页和窗口标题栏保持原样。[四页对照图](navigation.png)依次为设备管理、任务详情、历史记录、本机设置。

- 以 1585 × 992 像素设计稿左上角为原点。1586 像素宽的稿件也使用相同的左上锚点。下列坐标均为可见图形的左上角，右、下端点不计入尺寸。
- 返回箭头使用基准图的白色左箭头，无底板，位置 (42, 84)，尺寸 32 × 28。图标和文字相距 22 像素。
- 标题位置 (96, 82)，四字标题可见尺寸 128 × 30 像素，近白色。按约 32 像素字号、常规字重排版，最终以“任务详情”的实测字面为准。新增标题即使字数变化也固定起点和字号，只改变宽度。
- 缩放时对整组元素应用同一比例。禁止单独放大标题、挪动箭头或按标题宽度居中。

**Additional prompt for every secondary page**

Use 03-resume.png as the exact top-left navigation reference. Reuse its slim white back arrow at x=42 y=84 (32×28 px). Start the page title at x=96 y=82. Match the regular-weight white Chinese title 任务详情 at approximately 32 px, with visible ink 128×30 px for four characters. Do not enlarge, center, bold or reposition the heading. Preserve the window title bar.

**导航底图生成提示词**

Image 1 is a screenshot of the approved FileTransfer app. Prepare a clean background layer for the reusable navigation component. Edit the image by erasing the back arrow and page title 任务详情 only, immediately below the thin title bar line on the far left in the top left corner. Fill that small space with the seamless very dark navy background already behind it. This area at the top left under the logo MUST BE EMPTY, no arrows, no icons, no text. Preserve the rest of the image, original colors, dimensions, scale and framing.

最终使用内置 ImageGen 生成的空白导航底图和原稿箭头，按实测边界排版各页标题。任务详情沿用基准标题。


#### 界面通用提示词

Use case: ui-mockup. Image 1 is the approved visual reference for this specific Windows app. Create ONE production quality landscape 16:10 Windows application screenshot in Simplified Chinese, filling the image edge to edge. Same app FileTransfer, same exact folded cyan double ribbon logo, same dark midnight navy glass material, precise hairline blue borders, white and cool silver typography, restrained cyan, violet, beautiful flowing light. Preserve reference slim dark integrated top title bar: logo and FileTransfer, green dot and 在线 at left; at right a small devices icon '设备管理', gear icon, divider and Windows minimize, maximize, close. No surrounding desktop, browser, poster captions, collage, extra frames or sidebar. Keep typography big, beautifully spaced, high contrast and sharply legible, exact Chinese with no extra filler text. Use simple clean outline vector icons, no emoji. 

### 01-transfer.png

Update the reference active transfer main screen. Keep the glowing rings, premium laptop and tablet, perspective dotted grid and luminous flowing particles, scaled down to make the hero occupy just the top half of the window. Show BOTH directions at once for the same pair. Centered above the ribbon are two side-by-side balanced readouts separated by a very thin divider, cyan '发送 →' above bright white '86.5 MB/s', lavender '← 接收' above white '32.8 MB/s'. Opposing fine light trails cyan right and lavender left. Below the laptop '本机 · Windows', '192.168.1.8:9000' with small copy icon. Below the tablet an interactive softly outlined dropdown 'iPad Pro ⌄', '192.168.1.21:9000'. Between them beneath the trails put the two reference buttons '发送文件' and '发送文件夹' with plus and folder icons, then subtle caption '或拖放到这里，发送至 iPad Pro'. 
Lower half full width smoky glass queue. Header left '传输队列' then compact tabs '全部' (cyan underline), '发送', '接收', at right '并发 2 / 10' then a clock icon and '历史记录 ›'. Three elegant aligned compact wide rows. Each row has left artwork, name and size, direction and device, progress track and percent, speed/status, controls. 
Row 1 glacier photo thumbnail '冰岛航拍.mov', '2.72 GB / 4.00 GB', cyan '→ iPad Pro', cyan 68% progress, '86.5 MB/s', small pause and more icons. 
Row 2 violet 3D pen-nib folder icon '设计素材', '420 MB / 1 GB', lavender '← iPad Pro', lavender 42% progress, '32.8 MB/s', details chevron only.
Row 3 emerald code folder '项目源码', '600 MB / 2 GB', '→ MacBook Pro', dim 30% progress, amber '等待重连', small circular retry and details chevron. No extra rows. Match reference quality intricately.

### 02-devices.png

Show the DEDICATED device management page replacing the hero and queue. Top left back arrow before page title '设备管理'. Upper right '已连接  2 / 1000'. A restrained cyan-to-violet light trail sweeps behind this heading. Left 55% and right 45% aligned glass panels with generous negative space. 
LEFT pane title '已连接的设备', a small search field '搜索设备或 IP'. Two spacious rows, each with carefully rendered miniature hardware hovering on a subtle luminous elliptical base matching reference, green dot for online, device name, endpoint, one action and a small disconnect line icon. First selected with fine aqua border and checkmark 'iPad Pro', '192.168.1.21:9000', '当前接收方'. Second 'iPhone 16', '192.168.1.35:9000', button '设为接收方'. Below a thin divider and heading '离线设备', one muted laptop row 'MacBook Pro', '192.168.1.12:9000', button '重新连接'. 
RIGHT pane title '添加设备' with cyan plus icon. Draw a precise modern form: side-by-side labels 'IP 地址' and '端口', under them outlined input fields with '192.168.1.42' and '9000'. Next full-width label '连接密码（选填）' and empty outlined input with grey placeholder '未设置密码时留空' and eye icon. A wide luminous cyan primary button '连接设备'. A little below a divider and a local connection share block, icon of PC and text '本机地址' and '192.168.1.8:9000' with copy icon. No QR codes or device codes. Keep the two panes on one canvas, no large obscuring overlay. Refined, uncluttered native controls.

### 03-resume.png

Replace the main screen contents under the title bar with an immersive dedicated folder transfer detail screen. Back arrow '任务详情'. Depict a currently interrupted outgoing task. In the upper third place an exquisitely modeled luminous transparent blue open directory folder at left, files visible, then flowing cyan particles that dissolve into a subtle amber BROKEN LINK icon at center before reaching a dimmed laptop on the right, hovering over a muted ring. Below left '项目源码' and below right 'MacBook Pro' and '192.168.1.12:9000'. Center at top of the art a small amber dot '等待重连'. Beneath the icon readable '连接已中断，重连后从断点继续' and a crisp bright cyan retry button with circular arrow '立即重连'. 
Lower half integrated full width navy glass surface. Header '文件夹进度' then '600 MB / 2 GB' and a fine horizontal bar 30% filled cyan with '30%' at right. Below header a tidy list of exactly four files with aligned file, size and status columns, beautiful filetype pictograms. Row 1 '.gitignore' '2 KB' mint checkmark '传输完成'. Row 2 'assets / cover.png' '100 MB' mint checkmark '传输完成'. Row 3 'video / demo.mov' '500 MB / 1 GB' half-full slim track and amber '等待续传'. Row 4 'data / sample.bin' '900 MB' gray clock '排队中'. Preserve directories as text, no checkboxes or remove buttons or remote directory browser. Beautiful dark, functional, crisp.

### 04-history.png

Show a dedicated full-window history view under the same title bar instead of the active main hero. Back arrow then standard navigation title '历史记录' at upper left. Beneath it thin integrated filter tabs '全部' selected with cyan underline, '已发送', '已接收'. Upper right aligned search box '搜索文件或设备' with magnifier icon and a restrained muted coral outlined trash icon text button '清空记录'. Behind the header at right, a tasteful subtle translucent glass clock with cyan violet particle trails like the reference, fading into dark. Content below an elegant list of finished transfers grouped by date. Clearly separated day headers '今天' and '昨天', roomy structured rows, thumbnails at left, filename and size, time, direction with peer, completion status with green checkmark, actions at far right. 
Today row 1: bright glacier thumbnail '冰岛航拍.mov', '4.00 GB', '15:42', cyan arrow '发送至 iPad Pro', '传输完成', trash icon. Today row 2: violet pen-nib folder '设计素材', '1.00 GB', '14:20', lavender arrow '来自 iPad Pro', '传输完成', a visible outline folder button '打开所在目录' and trash icon. This received row should be subtly highlighted as hovered. 
Yesterday row 1: red PDF document '需求说明.pdf', '3.6 MB', '18:06', '来自 MacBook Pro', '传输完成', folder outline and trash icons. Yesterday row 2: warm alpine landscape thumbnail '日落.jpg', '8.2 MB', '10:24', '发送至 iPhone 16', '传输完成', trash icon. At bottom a small info icon with '删除记录不会删除本地文件'. No progress bars, no pause icons, no extra panels or popups.

### 05-settings.png

Show dedicated settings page underneath the same top title bar. Back arrow then standard navigation title '本机设置'. A large exquisitely rendered Windows laptop with abstract cyan screen hovering over two precise turquoise illuminated rings and faint perspective dotted grid occupies left 38%. Elegant flowing light ribbon drifts off left. Below laptop '本机 · Windows', green dot '在线', '192.168.1.8:9000' with copy icon. Right 62% of page a single elegant integrated smoky navy glass precision settings form.
Heading '连接设置'. Row label '监听端口' and outlined text field '9000'. Row label '本机密码（选填）' with empty field placeholder '未设置' and eye icon. Beneath a short subtle explanation '留空时，局域网内的设备无需密码即可连接'. Fine divider. Heading '文件接收'. A folder icon next to label '保存位置', a dark path field 'C:\Users\Alex\Downloads' and outlined button '更改'. Below understated info icon '自动接收文件，完成后校验完整性'. Fine divider. Heading '系统托盘'. '关闭窗口时最小化到托盘' with an on toggle cyan at far right. At bottom right action buttons secondary '取消' then primary cyan '保存设置'. Do not add theme, notification or accept/reject controls. Avoid other text. Carefully typeset each setting. Keep margins and space to breathe.

## 06-artwork.png · 设备与文件封面

[总览](06-artwork.png)由 40 张独立透明 PNG 排版。使用内置 ImageGen，三组素材均启用透明背景。设备、文件夹、文件的独立资源分别在 [device](../../artwork/device)、[folder](../../artwork/folder)、[file](../../artwork/file) 下。使用时保持原比例，状态颜色和发光底座由界面单独绘制。

队列、任务详情和历史记录使用相同的文件类型图标。图片与视频有本地缩略图时可优先显示缩略图。未知目录统一用常规文件夹，未知文件统一用常规文件，未知设备使用其他设备。目录类型优先于文件扩展名。

### 设备 · device

Create a single high resolution 4:3 transparent PNG sprite sheet of exactly TWELVE isolated detailed 3D device renders in a strictly aligned 4 column by 3 row grid, 4 across, 3 down. These are reusable equipment illustrations for a premium midnight blue file transfer desktop app. NO lettering, badges, platform labels or logos. Pixel transparent alpha between objects. Each of the twelve objects centered in its own invisible square cell with completely empty margins on all four sides. No grid lines, no backplates, no wallpaper outside screens, no glowing pedestals, no drop shadows outside hardware, no reflections beneath. Each device fills at most 80% of cell, never overlaps. Gorgeous industrial design, realistic 3/4 studio product angles showing displays facing viewer and slightly rotated, crisp edges, navy black satin aluminum or silver, bright cyan and lilac rim highlights, black thin bezels. Vivid luminous abstract silk wave wallpapers in cyan gradient to violet on each screen. Cohesive scale optimized for both small icons and hero art.
TOP ROW, from left to right: 1. Windows open dark graphite laptop with angular blue wave display and keyboard. 2. Windows desktop PC setup with a blue lit upright black tower alongside its slim monitor as ONE grouped object, no accessories. 3. Open silver MacBook laptop with black keyboard, tiny central screen notch and violet wave. 4. Silver all-in-one iMac with thin white screen bezel, chin and simple stand.
MIDDLE ROW from left to right: 5. Mac mini, small flat silver rounded square metal box, no display, slightly top-down. 6. Mac Studio, tall thick rounded silver square box with two front ports and card slot, no display. 7. Mac Pro tall silver perforated metal tower with handles and feet, no display. 8. Generic device for unknown platform: a single compact futuristic floating silver-edged translucent dark cyan glass cube with an illuminated linked nodes glyph on its front, no monitor.
BOTTOM ROW from left to right: 9. iPhone portrait screen with black pill island and rounded titanium edges. 10. iPad tablet with 4:3 proportions in portrait mode. 11. Android portrait phone, rectangular dark graphite frame tiny circular centered punch hole, green to teal wave wallpaper. 12. Android tablet widescreen landscape orientation with teal green wave wallpaper. All display fronts visible. Strict grid with 4 icons on EACH row.

### 文件夹 · folder

Asset type: one high resolution transparent PNG sprite sheet for a futuristic midnight dark file manager UI. 4:3 canvas. EXACTLY 12 separate folder icons in an evenly spaced 4 column × 3 row rectangular grid, FOUR icons per row. No captions or text. All transparent alpha outside the objects. No frames, no backplates, no grid lines, no shadows extending beyond objects, no background. Each icon centered in its own equal square with 12% empty margin each side and same visual scale; never touch. 
Art direction: exquisite 3D translucent jewel-toned glass folders, front view almost straight on with subtle depth, tab top left, rounded corners, beautifully beveled glossy edge with cyan rim lights, open a little at top with matching insert. Identical clean recognizable silhouette across all 12. Big white raised luminous pictogram on center of front face, bold simple and readable at small sizes. No small repeated motifs. For a professional dark OS, not toys.
Top row left to right: 1) plain regular sapphire blue folder EMPTY WITHOUT ANY SYMBOL OR DECORATIONS. 2) cyan documents folder with white sheet of paper with three lines. 3) turquoise pictures folder with white mountain and sun photo symbol. 4) violet video folder with white play triangle.
Middle row: 5) magenta music folder with white double musical note. 6) cerulean downloads folder with white down arrow onto tray. 7) indigo desktop folder with white computer monitor glyph. 8) emerald code folder with big white angle brackets and diagonal slash.
Bottom row: 9) lavender design folder with white fountain pen nib glyph. 10) amber archives folder with vertical metal zipper. 11) aquamarine backup folder with white circular arrow around clock. 12) bright blue camera folder with white camera glyph. Ensure uniform design. No words, no numbers or letters, no extraneous elements.

### 文件 · file

Design a single SQUARE high resolution transparent PNG app asset sprite sheet, exactly SIXTEEN individual premium glass file icons, in a STRICT FOUR BY FOUR evenly spaced square grid, four per row. Each icon is neatly centered in its own invisible square cell with transparent space on every side, looks gorgeous on navy UI. True transparent alpha. NO background. No shadows cast outside icons. No words or captions beyond requested glyphs. No frames or gridlines. All sixteen identical outer silhouettes: individual vertical document sheet, rounded corners and obvious triangular folded upper-right corner. Near frontal view, beautifully glossy semi-translucent sapphire glass, vibrant rich gradients, silver luminous bevel along edges. Each file has just one simple oversized crisp white pictogram in the center for legibility at small size. Elegant futuristic professional modern desktop OS icon family, consistent scale and angle. Keep clear gaps.
FIRST ROW, left to right: 1. regular file, plain cool silver-gray blank folded sheet, absolutely no markings. 2. blue text file with three horizontal white lines. 3. ruby red PDF document with bold white letters PDF. 4. cobalt blue word processor document with bold white W.
SECOND ROW: 5. emerald green spreadsheet file with white spreadsheet grid glyph. 6. orange presentation file with white pie chart. 7. cyan photograph file with white mountain and sun. 8. violet video file with white play triangle.
THIRD ROW: 9. magenta audio file with white double music note. 10. amber compressed archive file with a single prominent metal zipper. 11. mint teal source code file with white angle brackets around slash. 12. lavender graphic design file with white fountain pen nib glyph.
FOURTH ROW: 13. dark blue executable application file with prominent silver gear. 14. blue-gray disk image file with a shiny iridescent compact disc. 15. purple font file with bold white Aa. 16. turquoise data file with a white stacked cylinder database symbol. No other elements.
