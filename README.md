## kaf-cli

> 把txt文本转成epub电子书的命令行工具

### 功能
- 傻瓜操作模式(把txt文件拖到`kaf-cli.exe`上面自动转换)
- 自定义封面
- 支持生成Orly风格的书籍封面
- 自动识别书名和章节(示例中所有用法都会自动识别)
- 自动识别字符编码(自动解决中文乱码),识别不准时可以用 -encoding 强制指定
- 自定义章节标题识别规则
- 自定义卷的标题识别规则
- 自动给章节正文生成加粗居中的标题
- 卷名使用精美的双线边框样式
- 章节序号和标题分离显示（可选）
- 自定义 CSS 样式支持
- 智能 HTML 标签处理（保留 epub 支持的标签，转义其他标签）
- 自定义标题对齐方式
- 段落自动识别
- 段落自动缩进
- 自定义段落缩进字数
- 自定义段落间距
- 自定义行间距
- 自定义书籍语言
- epub格式支持嵌入字体
- 知轩藏书格式文件名会自动提取书名和作者, 例: `《希灵帝国》（校对版全本）作者：远瞳.txt` 或 `《希灵帝国》作者：远瞳.txt`
- 超快速(epub格式生成300章/s以上速度, 4000章15s不到)
- 自动转为mobi格式

### 下载
- 电脑版kaf-cli: [Github下载](https://github.com/ystyle/kaf-cli/releases/latest)
- 手机版kaf: [Github下载](https://github.com/ystyle/kaf-cli/releases/tag/android)
- 电脑版wifi传书kaf-wifi: [Github下载](https://github.com/ystyle/kaf-wifi/releases/latest)
- 全部软件 [百度网盘下载 `https://pan.baidu.com/s/1EPkLJ7WIJYdYtRHBEMqw0w?pwd=h4np`](https://pan.baidu.com/s/1EPkLJ7WIJYdYtRHBEMqw0w?pwd=h4np)
- 包管理器安装:
  - Archlinux 可以在aur上安装 [`yay -S kaf-cli kaf-wifi`](https://aur.archlinux.org/packages/kaf-cli/) (包括龙芯loongarch64版本)
  - windows使用winget: `winget install kaf-cli`

### Agent Skill 安装

kaf-cli 提供了 Agent Skill，安装后 AI 编程助手（Claude Code、Cursor、OpenCode 等）可以直接帮你转换小说。

```shell
npx skills add ystyle/kaf-cli
```

### 桌面 GUI

不想记参数可以用桌面版:把 txt 拖进窗口, 填书名作者, 点「开始转换」。

![kaf-cli 桌面版的转换队列页](docs/images/gui-queue.png)

窗口分四页:

| 页 | 做什么 |
| --- | --- |
| 转换队列 | 拖文件进来, 看每本的状态与进度 |
| 章节与正则 | `-match` / `-volume-match` / `-exclude` 这些章节识别规则 |
| 封面与排版 | 封面来源、字体、缩进、行高、自定义 CSS 文件 |
| CLI 与日志 | 当前选项等价于哪条命令, 以及 kaf-cli 的实时输出 |

排版、语言、编码与上次输出目录会记在 `%AppData%\kaf-cli\preferences.json`(Windows),
新入队的书默认沿用它; 窗口尺寸与位置由界面引擎自己记。转换完会弹一条提示,
带「打开所在文件夹」按钮。

构建 (需要 Go 1.27+ 与 [just](https://github.com/casey/just)):

```shell
git clone https://github.com/rfiacne/kaf-cli.git
cd kaf-cli
just gui-build   # 产物在 gui/build/windows-amd64/
```

`just gui-dev` 直接开窗口跑当前代码, `just gui-test` / `just gui-lint` 只跑 gui 这个
子模块的测试与 lint。GUI 代码在 `gui/`, 是个独立 Go module, 直接调 `kafcli.Convert`
等库函数, 不 exec 命令行; 界面引擎是 [MyGo](https://github.com/egoist/mygo)。
目前只做了 Windows(macOS / Linux 的打包 MyGo 也支持, 但没人跑过)。

### 使用方法
1. 解压, 把小说直接拖到 `kaf-cli.exe` 文件上面
1. 等转换完，目录下会生成epub、azw3、mobi文件
   - mobi格式需要有kindlegen才会生成(windows、mac版本已经自带)
1. 自定义封面功能
   在拖拽模式下, 如果目录下有`cover.png`文件会自动添加为封面、支持jpg、png格式， 如果需要指定其它文件或jpg格式需要使用命令行模式   
1. 其它自定义功能请用命令行模式

### 效果
![效果图片](assets/2021-06-20_12-13-34.png)
![效果图片](assets/2020-01-21_12-02.png)

### 命令行模式参数

以下输出由 `kaf-cli -h` 直接生成,与当前代码保持一致:

```text
Usage of kaf-cli:
  -align string
    	标题对齐方式: left、center、right。环境变量KAF_CLI_ALIGN可修改默认值 (default "center")
  -author string
    	作者 (default "YSTYLE")
  -bookname string
    	书名: 默认自动识别(正文开头优先,识别不到用文件名)
  -bottom string
    	段落间距(单位可以为em、px) (default "1em")
  -cover string
    	封面: 本地图片路径(jpg、png)、none(不使用封面)、orly(联网生成 O'Reilly 风格封面)。指定的图片不存在时自动不使用封面 (default "cover.png")
  -cover-orly-color string
    	orly封面的主题色, 可以为1-16和hex格式的颜色代码, 不填时随机
  -cover-orly-idx int
    	orly封面的动物, 可以为0-41, 不填时随机, 具体图案可以查看: https://orly.nanmu.me (default -1)
  -custom-css string
    	自定义 CSS 内容, 原样追加到默认样式之后
  -custom-css-file string
    	自定义 CSS 文件路径, 优先级高于 -custom-css
  -encoding string
    	txt 编码: 留空自动探测。可填 utf-8、gb18030、gbk、big5 等常见编码名
  -exclude string
    	排除无效章节/卷的正则表达式 (default "^第[0-9一二三四五六七八九十零〇百千两 ]+(部门|部队|部属|部分|部件|部落|部.*：$)")
  -filename string
    	txt 文件名
  -font string
    	嵌入字体, 之后epub的正文都将使用该字体
  -format string
    	书籍格式: all、epub、mobi、azw3, 可以用逗号组合(如 epub,azw3)。环境变量KAF_CLI_FORMAT可修改默认值 (default "all")
  -indent uint
    	段落缩进字数 (default 2)
  -lang string
    	设置语言: en,de,fr,it,es,zh,ja,pt,ru,nl。环境变量KAF_CLI_LANG可修改默认值 (default "zh")
  -line-height string
    	行高(用于设置行间距, 默认为1.5rem)
  -match string
    	匹配标题的正则表达式, 不写可以自动识别, 如果没生成章节就参考教程。例: -match 第.{1,8}章 表示第和章字之间可以有1-8个任意文字
  -max uint
    	标题最大字数 (default 35)
  -out string
    	输出文件名，不需要包含格式后缀
  -separate-chapter-number
    	是否分离章节序号和标题样式（序号单独一行显示）
  -tips
    	添加本软件教程 (default true)
  -title-size string
    	章节标题字号, 单位rem, 不填时默认1.8
  -unknow-title string
    	已废弃:请改用 -unknown-title,两者等价 (default "章节正文")
  -unknown-title string
    	未知章节默认名称 (default "章节正文")
  -volume-match string
    	卷匹配规则,设置为false可以禁用卷识别 (default "^第[0-9一二三四五六七八九十零〇百千两 ]+[卷部]")
```

环境变量开关(命令行、kaf-mcp、cgo 调用方都适用):

| 变量 | 作用 |
| --- | --- |
| `KAF_CLI_ALIGN` | 标题对齐默认值 |
| `KAF_CLI_LANG` | 语言默认值 |
| `KAF_CLI_FORMAT` | 输出格式默认值 |
| `KAF_DIR` | kaf-mcp 启动时切换到的工作目录 |
| `LOGGER` | 设为 `true` 时 kaf-mcp 把日志写到 `~/kaf-mcp.log`,否则写 stderr |
| `KAF_CLI_TELEMETRY` | 设为 `off`/`0`/`false`/`no` 关闭使用统计上报 |
| `KAF_CLI_NO_TELEMETRY` | 通用不追踪开关,非空即关闭上报 |

>PS: 在darwin(mac、osx)上`-tips`参数要设置为false的方法 `kaf-cli -filename 小说.txt -tips=0`

### 命令行模式说明

转换`全职法师.txt`, 并设置作者名为`乱`
```shell
# windows 10: win + s 搜索powershell 
cd d:/
d:/kaf-cli.exe -author 乱 -filename d:/全职法师.txt

# linux / mac下, 把kaf-cli-linux/kaf-cli-darwin重命名为kaf-cli, 放到用户目录
# 把小说和kaf-cli放到用户目录下,  打开终端执行
cd ~
./kaf-cli -author 乱 -filename ./全职法师.txt

# 如果kaf-cli放到path里了, 或者在aur安装的可以执行:
kaf-cli -author 乱 -filename ~/全职法师.txt

# 命令行的简单模式（功能和拖拽模式一样）
kaf-cli ~/全职法师.txt

# 文件名也可以写在参数前面,后面的参数同样生效
kaf-cli ~/全职法师.txt -format epub
```

#### 产物放在哪

不指定 `-out` 时,产物写在**当前工作目录**下、以书名命名,而不是跟 txt 原文件放一起。
想把产物放回原文所在目录,请显式传 `-out`:

```shell
kaf-cli -filename ~/books/全职法师.txt -out ~/books/全职法师
```

不传 `-out` 时输出名由书名派生,会做文件名清洗:`/ \ : * ? " < > |` 换成 `_`、
空白折叠、按 200 字节预算截断(避开文件系统的文件名长度上限)。因此书名带冒号或斜杠时,
产物名和书名不会完全一致。显式传 `-out` 时路径原样使用,不做任何清洗。

`-out` 里的目录必须已经存在,kaf-cli 不会替你建目录;不存在时会在解析之前
就报 `输出目录不存在` 退出,而不是把整本书解析完才失败。
#### 退出码

| 退出码 | 含义 |
| --- | --- |
| `0` | 转换成功 |
| `1` | 参数错误,或至少一个格式转换失败 |
| `2` | 读取/解析 txt 失败(文件不存在、无法读取等) |
| `130` | 被 Ctrl-C 中断(128+SIGINT) |

转换途中按 Ctrl-C 会中止解析、中断封面下载、终止 kindlegen 子进程。
已经写出的产物可能是不完整的,需要删掉后重跑。

#### 空文件与没识别到章节会失败

文件为空、只有空白字符,或整本读下来既没识别到章节标题也没读到正文时,
`Parse` 直接报错并以退出码 `2` 退出,**不会**产出一本只有封面和制作说明的空书。
错误信息会提示用 `-match` 指定标题规则,例:

```bash
kaf-cli -filename 书.txt -match "第.{1,8}章"
```

只有章节标题、正文为空的清单式文件不算空书,照常转换。

#### `-out` 不需要带格式后缀

产物名是“输出名 + 格式后缀”拼出来的。写 `kaf-cli -out 书.epub` 时,`.epub`
会被当作基础名的一部分去掉(stderr 留一行 `提示: ...`),产物是 `书.epub` 而不是 `书.epub.epub`。
只认 `.epub`、`.mobi`、`.azw3` 三种后缀,书名里带其它点(如 `第2.0版`)原样保留。

#### 封面拿不到不会中断转换

`-cover orly` 生成失败(离线、服务不可用)、或者显式指定的本地封面路径不存在时,
会降级为**无封面继续转换**,stderr 里留一行 `提示: ...`,退出码仍是 `0`。
默认值 `cover.png` 找不到时不提示,因为拖拽模式下本来就没封面。
脚本里需要知道有没有丢封面,就查 stderr 的提示行。

### 自定义 CSS 样式

kaf-cli 支持通过 CSS 文件自定义样式，可以覆盖默认的样式设置。

#### 可用的 CSS 类名

- `h2.volume` - 卷名样式
- `h3.title` - 章节标题样式
- `h3.title span.chapter-number` - 章节序号样式
- `.content` - 正文段落样式
- `body` - 整体样式

#### 使用示例

1. 创建一个 CSS 文件（如 `mystyle.css`）：
```css
/* 修改卷名样式 */
h2.volume {
    border-top: 5px solid red;
    border-bottom: 5px solid red;
    color: darkred;
}

/* 修改章节标题样式 */
h3.title {
    color: blue;
    border-bottom: 3px solid blue;
}

/* 修改章节序号样式 */
h3.title span.chapter-number {
    color: green;
}
```

2. 使用 `-custom-css-file` 参数（也可以用 `-custom-css` 直接内联一段 CSS）：
```shell
kaf-cli -filename 小说.txt -custom-css-file mystyle.css
kaf-cli -filename 小说.txt -custom-css ".content { text-indent: 4em; }"
```

>自定义 CSS 按原文拼接在默认样式之后，`%` 等字符不会被转义；优先级高于默认样式。

#### 高级用法

- 调整行间距：`.content { line-height: 2; }`
- 修改字体大小：`h3.title { font-size: 1.5em; }`
- 修改缩进：`.content { text-indent: 4em; }`
- 修改边距：`body { margin: 2em; }`

### 自定义章节匹配规则
>以下全部示例都可以自动识别，不需要自己设定标题格式了， 一般用上用上面的例子就行了

>规则支持[正则表达式](http://deerchao.net/tutorials/regex/regex.htm)， 要自定义标题格式参考以下几个例子, 以下例子小说都在D盘

快速入门
>注意`.`是指任意字，`{1,8}`里边的数值代表1-8个字, `\d+`是指纯数字，`\w`是指中英文的字



自定义章节匹配, 章节格式为`第x节`: 
```shell
d:/kaf-cli.exe -filename d:/ebbok.txt -match "第.{1,8}节"
```

自定义章节匹配, 章节格式为`Section 1` ~ `Section 100`: 
```shell
d:/kaf-cli.exe -filename d:/ebbok.txt -match "Section \d+"
```

自定义章节匹配, 章节格式为`Chapter xxx`: 
```shell
d:/kaf-cli.exe -filename d:/ebbok.txt -match "Chapter .{1,8}"
```

### MCP 版本使用说明
>以cherry studio为例，kaf-mcp 和 kaf-cli 在同一个 [Release](https://github.com/ystyle/kaf-cli/releases/latest) 下载
- 1. 点击下载[kaf-mcp](https://github.com/ystyle/kaf-cli/releases/latest), 并解压, 复制kaf-mcp的路径
- 2. 配置mcp
   - 命令这里填上面的kaf-mcp命令的路径
   - 在环境变量里添加`KAF_DIR=xxx`, xxx换成txt小说所在的目录，转换后的小说也会放这里
   ![](assets/mcp-cherry-studio-config.png)
- 3. 在ai对话里转换小说
   ![](assets/mcp-cherry-studio-use.png)

### 数据上报与关闭

kaf-cli 会发送一次匿名使用统计(GA4)：操作系统、CPU 架构、输出格式和版本号，
用于判断还有多少人在用、需要优先适配哪个平台。
不上传文件名、书名、作者和任何正文内容；负责保存一个随机生成的匿名标识，
存在用户配置目录下的 `kaf-cli/config`。

发布构建如果没有注入上报凭据，则完全不会发起任何网络请求。

不想上报可以任选一种方式关闭（命令行、kaf-mcp、cgo 调用方都适用）：

```shell
# 任一即可
export KAF_CLI_TELEMETRY=off
export KAF_CLI_NO_TELEMETRY=1
```

### 在任意位置执行命令
- windows
  - 把`kaf-cli.exe` 和 `kindlegen.exe` 放`c:/windows/`下边
  - 以后可以把小说放任意目录，都可以很简单执行转换， 第一步只需要做一次， 以下为每次转换小说的操作，
    - 打开小说在的文件夹, 按住`Shift键`不放，鼠标右击文件夹空白位置
    - 在右键菜单选择 `用命令行打开` 或 `以PowerShell打开`
    - 以上命令可以改为 `kaf-cli.exe -filename 全职法师.txt`,  现在可以不用写盘符了
- linux(理论上mac也可以是这样的)
  - 软件可以放任意地方, 比如`~/application/kaf-cli`，在`~/.bashrc` 或 `~/.zshrc` 最后一行添加 `export PATH=$HOME/application:$PATH`
  - 打开终端, 执行命令为: `kaf-cli -filename ~/全职法师.txt`


### 手动把书转为kindle的mobi格式
>新版如果检测到有kindlegen程序时会自动转为mobi

1. 下载[kindlegen](https://github.com/ystyle/kaf-cli/releases/kindlegen/) (github备份，官网已经不提供下载)
2. 同样放到`d:`盘根目录下， 把epub拖拽到kindlegen.exe上面， 或执行以下命令转换
  ```shell
  cd d:/
  d:/kindlegen.exe d:/全职法师.epub
  ```
3. 在d盘就能找到mobi文件，复制到kindle的documents目录下，打开kindle就能看到小说了

