# FileTransfer · Windows 设计规范与提示词

[设计稿索引](README.md) · [离线预览](Windows设计稿.html) · [导航对照](states/navigation.png) · [旧稿提示词](../archive/pre-flow/prompts.md)

## 暗夜流光

以 [01-transfer.png](states/01-transfer.png) 为主画面。只使用暗夜流光主题。窗口正视、铺满画布，自定义标题栏。深蓝黑背景，青色向右表示发送，淡紫色向左表示接收。每个方向保留文字和箭头。设备以真实比例悬在细光环上，粒子光带穿过中部，保留上方读数的对比度。不要侧栏、仪表卡片、装饰性仪表盘或浏览器框架。离线预览的目录和工具栏属于评审工具。

- 窗口默认及最小设计尺寸 1586 × 992，按系统 DPI 等比换算。拉宽时左右文本区均分增量，队列优先扩展文件名和进度列。拉高时增加可见行，标题和操作区保持锚点。不做横竖布局切换。
- 背景 #071427 到 #071122，面板 #192C44 到 #0F1D32，描边 #314967。主文字 #F4F8FF，辅助文字 #A7BCD5。发送 #48EBE8，接收 #C2A2FF，成功 #59E6AD，警告 #FFD889，错误 #FF918F。
- Windows 中文使用微软雅黑，数字和拉丁字母优先使用 Segoe UI。标题栏高 56 px，主体左右边距 24 px。速度数字 60 px，正文 20–22 px，辅助信息 18–19 px。
- 两个文本框各高 121 px，内容为 3 行 × 27 px，四边各留 20 px。超出后框内滚动，操作按钮固定在框下。输入和接收各自独立。
- 主页只汇总当前目标的速度。下方任务行固定保留封面、文件名、方向、对端、进度、状态与操作。文件名过长时保留扩展名，中间省略，悬停显示全文。成功文案统一为“传输完成”。

## 二级页面的返回按钮与标题

![设备管理、任务详情、历史记录、本机设置](states/navigation.png)

参照 [03-resume.png](states/03-resume.png) 左上角。设备管理、任务详情、历史记录、本机设置以及所有衍生二级页面使用同一组件。坐标从窗口左上角起算，以可见字面为准。

- 白色细左箭头无底板，起点 (42, 84)，可见尺寸 32 × 28 px，与标题间隔 22 px。
- 标题起点 (96, 82)，常规字重，约 32 px。四个汉字可见字面约 128 × 30 px。更长标题向右延展，保持起点、字号与基线。箭头与文字共用返回区域，缩放整组进行。

Use 03-resume.png as the exact top-left navigation reference. Reuse its slim white back arrow at x=42 y=84 (32×28 px). Start the page title at x=96 y=82. Match the regular-weight white Chinese title 任务详情 at approximately 32 px, with visible ink 128×30 px for four characters. Do not enlarge, center, bold or reposition the heading. Preserve the window title bar.

## 页面与交互

- 01 以本机和单个目标为中心。在线时允许选择和拖放，显示全窗遮罩与设备名，释放前复查。异常优先在对应控件下解释操作。禁止弹出首次使用引导或系统通知。
- 02 在线优先，名称和地址并列。新增连接表单提供 IP、端口和可选密码。断开在线设备与移除离线记录使用不同图标。
- 03 顶部是封面、方向、状态与原对端。下方展示单文件或目录清单。只有发送端能暂停。中断与失败分别显示原因和可执行的恢复操作。
- 04 按天分组，支持文件名和设备搜索，删除与清空仅作用于本机已结束记录。清空确认给出实际条数。
- 05 本机监听和接收路径分区。提供多网卡地址复制、接收目录修改、关闭到托盘和异常重试。运行中端口修改失败时保留原监听。
- 07–52 逐张套用[索引中的状态说明](README.md#设计稿索引)，保留页面骨架和标题位置。出现弹窗时遮住底层点击区域。

## 动效

离线预览演示光环 3 秒呼吸、发送粒子 1.55 秒向右、接收粒子 2 秒向左、进度端点 1.5 秒闪烁。页面进入 240 ms 轻回弹，可点击按钮悬停放大至 103.5%，按下缩至 96%，松手后约 230 ms 回弹。待机、离线和中断时停用方向流动。可手动暂停，系统偏好减少动态效果时默认停用。

Windows 应用按正在传输的任务驱动粒子，首个速率样本到达之前就开始显示。主页只展示所选设备的方向，发送青色向右，周期 1.55 秒，接收淡紫色向左，周期 2 秒。双向传输时错开两条轨迹。任务详情按本任务方向显示，队列、总进度和传输中的文件子项在已传输部分显示流光。暂停、排队、中断、失败及等待保存确认时停止流动。完成反馈持续 0.6 秒。系统关闭动画时，保留固定位置的明暗反馈，不移动粒子或箭头。

原生实现时，设备切换、遮罩与列表插入沿用短回弹，完成时仅在进度末端出现一轮粒子。正文、输入光标和速度数字位置保持稳定。动效不延迟操作，不靠颜色或运动单独表达状态。

## 光带原图与生成提示词

[光带素材](assets/flow-wave.png)由 ImageGen 参考上一版传输主页生成。文字、图标和可变数据独立排版。线性图标采用 [Lucide](Lucide-LICENSE.txt)。

Extract a clean, continuous, ultrawide horizontal background plate for the top device-to-device visualization from the attached approved app design. Output ONLY background artwork. A panoramic very wide landscape wallpaper with 3:1 aspect ratio. Remove absolutely ALL text, devices, laptops, tablets, buttons, symbols, arrows, elliptical rings, window controls, title bars, icons, labels and UI panels. Keep only the beautiful thin wavy fiber-optic particle path and subtle perspective grid floor on a smooth very dark (#071222) midnight navy background, as in the reference. It should show a single soft glowing thin smooth horizontal S-wave of tiny elegant luminous individual points and fine hairlines stretching all the way left to right across the frame. The stream of light is cyan turquoise at left, blends to icy blue in the middle and switches to periwinkle violet at right. Slight gentle wave rises at 25%, dips at 50% and rises at 75%, entire amplitude confined to the middle 20% of the image height. The upper 38% is almost entirely empty dark navy. Lower 40% contains ONLY a very dim, precise, evenly spaced luminous blue dotted perspective floor grid fading into darkness along bottom edge, subtle and orderly with NO grid lines. Rich and beautifully detailed but unobtrusive, perfect for overlaying interface typography afterwards. No lettering, no illustrations of devices or objects, no stars, no interface.

## 06-artwork.png · 设备与文件封面

[总览](states/06-artwork.png)由 40 张独立透明 PNG 排版。使用内置 ImageGen，三组素材均启用透明背景。设备、文件夹、文件的独立资源分别在 [device](../../artwork/device)、[folder](../../artwork/folder)、[file](../../artwork/file) 下。使用时保持原比例，状态颜色和发光底座由界面单独绘制。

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

## 设备码复查

设备管理保留手动添加，增加本机设备码。白底留足静区，保持方形，不叠加标志或动效。密码仅在核对后写入码内。没有可用内网地址时不显示旧码。示例图无真实密码。

## 传输动效 · 流程 22

以[五端传输动效对照](../../../流程图/五端传输动效对照.html#win)中的原生帧为准。首页和详情按设备间的可用距离缩放 Mac 波形，速率与设备名保持静止。双向同传时青色发送在上，紫色接收在下。未选发送设备也要显示其他设备的来件。模拟任务仅用于取帧。

每方向等距分布 5 颗白芯粒子。发送向右 1550 ms，接收向左 2000 ms。双箭头随相位偏移。流星拖尾沿已走过的轨迹延伸，最长为轨道宽度的 14.8%。按 14 段曲线绘制外晕、彩色尾焰和白色亮芯，尾端收尖渐隐。发送向右拖尾在左，接收向左拖尾在右。开启减弱动态效果时仍保留完整轮廓。验收需单独检查头部后方的尾迹。进度扫光只覆盖已传部分，周期 1500 ms，端点呼吸同步。暂停与中断停止流动。完成时 8 颗绿色粒子扩散 600 ms，旧记录不重播。减少动态效果时保持位置固定。

复查时对齐 [8 个取样时刻](slices/transfer-motion.json)，另查队列、详情和完成后的静止帧。手机、平板、桌面保持相同时间参数，各端尺寸使用本地布局单位。
