"""Japanese drill normalization and reviewed vocabulary supplements."""
import csv
import html
import io
import json
import re

from sources import source

KANJI = re.compile("[一-鿿]")
HIRA = re.compile("[ぁ-ゖ]")
KATA = re.compile("[ァ-ヶー]+")
LONG = re.compile("[おこそとのほもよろごぞどぼぽょ]う|[うくすつぬふむゆるぐずづぶぷゅ]う|[えけせてねへめれげぜでべぺ]い")
VOICE = re.compile("[がぎぐげござじずぜぞだぢづでどばびぶべぼぱぴぷぺぽゔ]")


def category(word):
    if KANJI.search(word) and re.fullmatch("[一-鿿々ぁ-ゖァ-ヶー]+", word):
        return "kanji_reading"
    if re.fullmatch("[ぁ-ゖ]+", word):
        return "kana_adverb"
    if KATA.fullmatch(word):
        return "katakana_loan"
    raise ValueError(word)


def traps(word, reading):
    if not KANJI.search(word):
        return []
    return [key for key, match in (
        ("long_vowel", LONG.search(reading)), ("geminate", "っ" in reading),
        ("voiced", VOICE.search(reading)), ("okurigana", HIRA.search(word))
    ) if match]


def hira(text):
    return "".join(chr(ord(c) - 96) if "ァ" <= c <= "ヶ" else c for c in text)


# Typing-oriented Hepburn. Preserve ou / ei and expand the loanword length mark.
ROMA = {}
for consonant, row in {
    "": "あいうえお", "k": "かきくけこ", "s": "さしすせそ", "t": "たちつてと",
    "n": "なにぬねの", "h": "はひふへほ", "m": "まみむめも", "r": "らりるれろ",
    "g": "がぎぐげご", "z": "ざじずぜぞ", "d": "だぢづでど", "b": "ばびぶべぼ",
    "p": "ぱぴぷぺぽ",
}.items():
    for kana, vowel in zip(row, "aiueo"):
        ROMA[kana] = consonant + vowel
ROMA.update(し="shi", ち="chi", つ="tsu", ふ="fu", じ="ji", ぢ="ji", づ="zu",
            や="ya", ゆ="yu", よ="yo", わ="wa", を="wo", ん="n", うぃ="wi", うぇ="we",
            うぉ="wo", ふぁ="fa", ふぃ="fi", ふぇ="fe", ふぉ="fo", てぃ="ti", でぃ="di",
            しぇ="she", ちぇ="che", じぇ="je", いぇ="ye", てゅ="tyu", でゅ="dyu")
for kana, onset in zip("きしちにひみりぎじびぴ", "ky sh ch ny hy my ry gy j by py".split()):
    for small, vowel in zip("ゃゅょ", "auo"):
        ROMA[kana + small] = onset + vowel


def romanize(reading):
    out = ""
    while reading:
        c = reading[0]
        if c == "ー":
            out += out[-1]
        elif c == "っ":
            out += ROMA[reading[1]][0]
        elif len(reading) > 1 and reading[:2] in ROMA:
            out += ROMA[reading[:2]]
            reading = reading[1:]
        else:
            out += ROMA[c]
            if c == "ん" and len(reading) > 1 and reading[1] in "あいうえおやゆよ":
                out += "'"
        reading = reading[1:]
    return out


POS = {
    "名": "n", "名词": "n", "副": "adv", "副词": "adv", "ナ形": "adj-na",
    "イ形": "adj-i", "形容词": "adj-i", "形容动词": "adj-na", "连体": "adj-pn",
    "接续": "conj", "接续词": "conj", "感叹词": "int", "叹": "int", "专": "n", "专有词": "n", "连语": "exp",
    "动1": "v5", "动2": "v1", "动3": "vs",
}
GLOSS = re.compile(r"(?:[（(]([^）)]+)[）)])?[⓪①-⑳0-9 ]*(?:【([^】]+)】|([^（(\s]+) )(.+)")


def match_gloss(word, reading, gloss):
    match = GLOSS.fullmatch(gloss)
    if not match:
        return
    kana, tag, plain, meaning = match.groups()
    variants = []
    if KANJI.search(word):
        if not kana:
            return
        variants = re.sub("[0-9]", "", kana).split("/")
        if reading not in variants:
            if reading + "する" not in variants:
                return  # Homographs such as 弾く are unsafe to join on spelling alone.
            variants = []
    elif reading != hira(word):
        return
    tags = [POS[re.sub("^[自他]+", "", t)] for t in (tag or plain).split("·")]
    if tags == ["vs"] and not word.endswith("する"):
        tags.insert(0, "n")
    return ", ".join(tags), meaning.strip(), [v for v in variants if v != reading]


# Additional Simplified Chinese glosses keyed to unambiguous deck spellings.
EXTRA = {
    "n": """
こつ:窍门 くじ:抽签，彩票 そり:雪橇 コンタクト:接触，隐形眼镜
原典:原始文献 言論:言论 工学:工程学 皇居:皇宫 鉱業:矿业 交互:交替 考古学:考古学
鉱山:矿山 香辛料:香料，调味料 光沢:光泽 公団:公共事业机构 口頭:口头 公用:公务，公用 公立:公立
国防:国防 志:志向，心愿 誤差:误差 孤児:孤儿 骨董品:古董 昆虫:昆虫 財:财富，财产
財源:财源 作戦:作战计划，策略 酸:酸 産休:产假 産後:产后 産婦人科:妇产科 産物:产物
潮:潮水 歯科:牙科 結核:结核病 月謝:每月学费 家来:家臣，随从 原子:原子 元首:元首
原書:原版书 懸賞:悬赏 元素:元素 動力:动力 殿様:领主，老爷 富:财富 鳥居:神社鸟居
内部:内部 流し:洗涤槽 中程:中间 慣れ:习惯，熟练 荷:行李，负担 尿:尿 年賀:新年贺礼
年長:年长 年輪:年轮 農地:农田 刃:刀刃 配偶者:配偶 敗戦:战败 倍率:倍率，竞争比率
一部分:一部分 一気:一口气 いびき:鼾声 異論:异议 受け入れ:接纳，接收 うたた寝:打盹 訴え:诉求，控诉
梅干し:盐渍梅干 売り出し:开卖，促销 運輸:运输 お産:分娩 御世辞:恭维话 お供:陪同，随从 お袋:母亲
お宮:神社 おむつ:尿布 檻:笼子 外相:外交部长 街道:大道，公路 街頭:街头 顔付き:神色，长相
かかと:脚后跟 学芸:学问与艺术 学士:学士 各種:各种 隔週:每隔一周 楽譜:乐谱 革命:革命
化繊:化学纤维 家畜:家畜 花粉:花粉 貨幣:货币 粥:粥 眼科:眼科 眼球:眼球
慣習:习惯，习俗 観衆:观众 関税:关税 岩石:岩石 幹線:干线 観点:观点，角度 元年:元年
基金:基金 既婚:已婚 議事堂:议会大厦 汽船:轮船 議題:议题 気立て:性情 起点:起点
技能:技能 規範:规范，准则 気風:风气，气质 期末:期末 規約:规约，章程 客観:客观 球根:球根
宮殿:宫殿 旧知:老相识 教科:教学科目 凶作:歉收 業者:从业者，商家 教職:教师职业 共和:共和制
漁船:渔船 漁村:渔村 気流:气流 近郊:近郊 空間:空间 茎:茎 蔵:仓库
軍艦:军舰 君主:君主 軍服:军装 芸:技艺 天災:天灾 点線:虚线 天体:天体
天地:天地 胴:躯干 同級:同年级 道場:道场 死刑:死刑 雫:水滴 子息:令郎
憧れ:向往，憧憬 当て字:借音汉字 霰:霰，小冰粒 有り様:状况，样子 生き甲斐:生活的意义 異性:异性 樹木:树木
準急:准快车 城下:城堡周边的街区 情勢:形势 使用人:佣人 諸君:诸位 初版:初版 庶務:总务，杂务
調べ:调查，曲调 陣:阵地，阵营 新婚:新婚 真珠:珍珠 親善:友好 神殿:神殿 進度:进度
新入生:新生 人民:人民 水田:水田 数詞:数词 裾:衣摆，山脚 聖書:圣经 税務署:税务局
伜:儿子 世辞:客套话 接続詞:连词 攻め:进攻 戦災:战灾 船舶:船舶 蔵相:财政大臣
そこら:那一带 大便:大便 他動詞:及物动词 他方:另一方面 短歌:短歌 炭素:碳 短大:短期大学
旦那:丈夫，老爷 短波:短波 乳:乳汁 茶の湯:茶道 蝶:蝴蝶 聴覚:听觉 長官:长官
聴診器:听诊器 塵取り:簸箕 使い道:用途 つかの間:片刻 作り:构造，做法 造り:构造，布局 釣り鐘:吊钟
吊り革:车内吊环 できもの:疖子，肿块 鉄鋼:钢铁 てっぺん:顶端 鉄棒:单杠 田園:田园 連邦:联邦
労力:劳力，精力 詫び:道歉 和文:日文 恥:羞耻 実業家:实业家 助動詞:助动词 屎尿:粪尿
斜面:斜坡 周期:周期 十字路:十字路口 宿命:宿命 主権:主权 主体:主体 風習:风俗
物体:物体 浮力:浮力 付録:附录，赠品 文語:书面语，文言 分母:分母 粉末:粉末 兵士:士兵
平方:平方 穂:穗 防火:防火 放射能:放射性 暴風:暴风 牧師:牧师 捕鯨:捕鲸
母校:母校 母国:祖国 干し物:晾晒物 ほとり:岸边，附近 本文:正文 真下:正下方 まと:靶子，目标
纏まり:统一，条理 纏め:总结，汇总 真ん前:正前方 味覚:味觉 微塵:微尘，丝毫 見せ物:供人观赏的表演 民宿:民宿
民俗:民俗 婿:女婿，新郎 結び付き:联系，结合 目付き:眼神 目途:目标，眉目 股:大腿 腿:大腿
闇:黑暗，暗中交易 ゆとり:余裕，宽裕 弓:弓 与党:执政党 利子:利息 立方:立方 領海:领海
領地:领地 旅客:旅客 林業:林业 花びら:花瓣 腹立ち:气愤 原っぱ:空地，草地 張り紙:告示
版画:版画 万人:所有人 一頃:一度，某一时期 雛:雏鸟，雏偶 日の丸:日本国旗 火花:火花 標語:标语
""",
    "n, vs": """
現像:冲洗底片 兼用:兼用，两用 合議:共同商议 行進:行进，游行 降水:降水 合成:合成 抗争:抗争
後退:后退 講読:讲读 購読:订阅 購買:购买 公募:公开招募 護衛:护卫 逆立ち:倒立
飼育:饲养 結合:结合 冬眠:冬眠 討論:讨论 特派:特派 共稼ぎ:夫妻双方工作 内蔵:内置
燃焼:燃烧 排水:排水 一別:一别，分别 落葉:落叶 おんぶ:背在背上 介抱:照料，护理 駆けっこ:赛跑
化合:化合 灌漑:灌溉 観覧:参观，观赏 休学:休学 休戦:停战 共学:男女同校 教習:教授技能，训练
局限:局限，限定 居住:居住 許容:容许 勤労:劳动 転任:调职 逃走:逃跑 統治:统治
思考:思考 自首:自首 辞職:辞职 移行:转移，过渡 守備:防守 指令:指令 新築:新建
進展:进展 信任:信任 崇拝:崇拜 成育:成长，发育 静止:静止 盛装:盛装打扮 製鉄:炼铁
征服:征服 整列:列队 宣教:传教 団結:团结 探検:探险 中和:中和 沈没:沉没
転回:转向，转折 論議:讨论 発芽:发芽 私有:私有 修学:求学 就業:就业，工作 比例:成比例
武装:武装 扶養:抚养，赡养 分業:分工 噴出:喷出 分離:分离 返済:偿还 放出:释放
紡績:纺纱 膨張:膨胀 模索:摸索，探索 濫用:滥用 冷蔵:冷藏
""",

    "adv": """
さぞ:想必，一定 さきに:先前
ことごとく:全部，无一例外 とかく:动不动，往往 とっさに:瞬间，立刻 なにより:比什么都重要 なるたけ:尽可能 なんなり:无论什么 嫌々:不情愿地
かりに:假如，暂时 かろうじて:好不容易，勉强 きちっと:整整齐齐，准确地 敢えて:特意，敢于 いたって:极其 ずらっと:排成长列 つくづく:深切地，仔细地
努めて:尽量 じっくり:仔细地，耐心地 まさしく:的确，正是 まして:更何况 まるっきり:完全，彻底 無闇に:胡乱，过分 びっしょり:湿透
""",
    "adj-na": """
厳密:严密，严格 高尚:高尚 孤独:孤独 のどか:悠闲，宁静 おおげさ:夸张 微か:微弱，隐约 過密:过密
簡易:简易 肝腎:关键，重要 簡素:朴素，简洁 きらびやか:华丽，灿烂 すみやか:迅速 清純:清纯 正常:正常
静的:静态的 先天的:先天的 不振:低迷，不景气 ふんだん:充足 まちまち:各不相同 良質:优质 冷淡:冷淡
遥か:遥远
""",
    "adj-i": """
けがらわしい:污秽，可耻 尊い:宝贵，尊贵 貴い:珍贵，尊贵 いやらしい:令人反感，下流 おびただしい:数量惊人 呆気ない:过于简单，令人扫兴 すがすがしい:清爽
素っ気無い:冷淡 たくましい:健壮，坚强 たやすい:容易 でかい:巨大 ふさわしい:相称，合适 目覚しい:显著，惊人
""",
    "v5": """
こす:过滤 さらう:绑架 すくう:舀起 つぶる:闭上眼睛 またがる:跨坐
さえずる:鸟鸣 けなす:贬低，贬损 ねだる:缠着要 いたわる:体恤，爱护 うつむく:低头 納まる:收纳妥当，缴清 治まる:平息，安定
おだてる:吹捧 かさばる:体积大，占地方 かさむ:增加，增多 きしむ:嘎吱作响 くぐる:钻过，穿过 口吟む:哼唱 いじる:摆弄，拨弄
記す:记下，记载 澄ます:使澄清，装模作样 そらす:移开，转移 立ち去る:离去 つねる:拧，掐 呟く:嘟哝，低语 恥じらう:害羞，羞怯
舞う:飞舞，起舞 むしる:拔掉，揪下 召す:召见，享用 弱る:衰弱，为难
""",
    "v1": """
生ける:插花
こじれる:变复杂，恶化 仕入れる:进货，获取 とがめる:责备 とぎれる:中断 とぼける:装糊涂 寝かせる:使躺下，搁置 叶える:实现愿望
あつらえる:定做 案じる:担心，挂念 手掛ける:亲手从事 躾ける:管教 萎びる:枯萎，干瘪 へりくだる:谦逊 もめる:起争执
緩める:放松，放宽 はまる:嵌入，沉迷
""",
    "conj": """
しかしながら:然而 及び:以及
""",
    "loans": """
シート:座位，薄片 ドライクリーニング:干洗 トランジスター:晶体管 ナイター:夜间比赛 ネガ:底片 ガレージ:车库 クレーン:起重机
スチーム:蒸汽 スト:罢工 スポーツカー:跑车 ゼリー:果冻 ソロ:独奏，独唱 ダース:一打 タイピスト:打字员
レントゲン:射线检查 ワット:瓦特 パジャマ:睡衣 ジャンル:体裁，类别 ブザー:蜂鸣器 フロント:前台 ペア:一对
ポット:壶，热水瓶 ボルト:螺栓，伏特 ポンプ:泵 マイクロフォン:麦克风 ミスプリント:印刷错误 ムード:气氛 パトカー:巡逻警车
""",
}

# surface, reading(s), POS, zh, en. The first reading is the drill default.
FOCUS = """
踏襲 とうしゅう n,vs 沿袭，照搬前例 following precedent
刷新 さっしん n,vs 革新，彻底更新 overhaul; renewal
蔑ろ ないがしろ adj-na 轻视，置之不理 neglect; disregard
滞る とどこおる v5 停滞，拖欠 to stagnate; to fall into arrears
侮る あなどる v5 轻视，小看 to underestimate; to scorn
捗る はかどる v5 进展顺利 to make good progress
綻びる ほころびる v1 开线，绽开，露出笑容 to come apart at the seams; to break into a smile
唆す そそのかす v5 唆使，怂恿 to incite; to egg on
憤る いきどおる v5 愤慨，愤怒 to feel indignant
詔 みことのり n 诏书，天皇的命令 imperial edict
礎 いしずえ n 基石，基础 cornerstone; foundation
培う つちかう v5 培养，培育 to cultivate; to foster
賄う まかなう v5 负担费用，供给 to cover expenses; to provide for
賜る たまわる v5 承蒙赐予，赏赐 to receive humbly; to bestow
携わる たずさわる v5 参与，从事 to be involved in
赴く おもむく v5 前往，趋向 to proceed to; to tend toward
遮る さえぎる v5 遮挡，打断 to obstruct; to interrupt
覆す くつがえす v5 推翻，颠覆 to overturn; to reverse
倣う ならう v5 仿效，遵循 to follow an example
諭す さとす v5 劝诫，开导 to reason with; to admonish
宥める なだめる v1 安抚，劝慰 to soothe; to pacify
貶める おとしめる v1 贬低，蔑视 to disparage; to demean
おめおめ おめおめ adv 厚颜无耻地，丢脸地 shamelessly; ignominiously
まざまざ まざまざ adv 清清楚楚地，历历在目 vividly; distinctly
しげしげ しげしげ adv 仔细端详，频繁地 intently; frequently
やんわり やんわり adv 委婉地，柔和地 gently; tactfully
うやむや うやむや adj-na 含糊不清，不了了之 vague; left unsettled
あべこべ あべこべ adj-na 颠倒，相反 the other way around
すべからく すべからく adv 理应，务必 as a matter of course; ought to
あたかも あたかも adv 宛如，恰似 just as if
さも さも adv 看上去很，仿佛 as if; seemingly
ひたすら ひたすら adv 一心一意地 single-mindedly
まんざら まんざら adv 未必，不见得（常接否定） not altogether; not necessarily (with a negative)
なまじ なまじ adv 贸然，反因略懂而坏事 rashly; with only partial knowledge, to one's detriment
ずるずる ずるずる adv 拖延不决，拖拉地 dragging on; indecisively
ぺこぺこ ぺこぺこ adv 饿扁了，点头哈腰地 very hungry; bowing repeatedly
ぶらぶら ぶらぶら adv 闲逛，摇摆 aimlessly; swinging loosely
ふらふら ふらふら adv 摇摇晃晃，头晕 unsteadily; feeling dizzy
だぶだぶ だぶだぶ adj-na 肥大，松垮 baggy; loose-fitting
高原 こうげん n 高原 plateau; highlands
依存 いぞん/いそん n,vs 依赖，依存 dependence; reliance
共存 きょうぞん/きょうそん n,vs 共存 coexistence
最中 さなか/さいちゅう n 正当……之际 in the midst of
溝 みぞ/どぶ n 沟，排水沟 ditch; gutter
脅かす おびやかす v5 威胁，危及 to threaten; to endanger
堪える たえる v1 忍受，经受 to endure; to withstand
弾く はじく v5 弹开，拨动 to flick; to repel
手数 てかず/てすう n 手续，麻烦 trouble; effort
出生 しゅっしょう/しゅっせい n,vs 出生 birth
物資 ぶっし n 物资 supplies; material resources
いかにも いかにも adv 的确，果然 indeed; quite
かかと かかと n 脚后跟，鞋跟 heel
おんぶ おんぶ n,vs 背在背上 carrying someone on one's back
そこら そこら n 那一带，附近 around there; nearby
そらす そらす v5 移开，转移，向后弯 to avert; to divert; to bend back
とかく とかく adv 动不动，往往 to be apt to; often
とぼける とぼける v1 装糊涂 to play dumb
つくづく つくづく adv 深切地，仔细地 deeply; intently
努めて つとめて adv 尽量 as far as possible
母国 ぼこく n 祖国 home country
アプローチ あぷろーち n,vs 接近，研究方法 approach; method
カンニング かんにんぐ n,vs 考试作弊 cheating on an exam
ソース そーす n 调味汁，来源 sauce; source
ポーズ ぽーず n 姿势，暂停 pose; pause
ペア ぺあ n 一对 pair
フロント ふろんと n 前台 reception desk
代弁 だいべん n,vs 代言，代为陈述 speaking on behalf of someone
重複 ちょうふく/じゅうふく n,vs 重复，重叠 duplication; overlap
控える ひかえる v1 克制，暂缓，记下 to hold back; to refrain; to note down
湿気る しける v1 受潮 to become damp
はまる はまる v5 嵌入，沉迷 to fit into; to get hooked on
察する さっする vs 察觉，体谅 to sense; to sympathize with
一見 いっけん n,adv 乍一看，一瞥 at first glance; a glimpse
尊い とうとい/たっとい adj-i 宝贵，尊贵 precious; noble
貴い とうとい/たっとい adj-i 珍贵，尊贵 precious; noble
歪む ゆがむ/ひずむ v5 变形，扭曲 to warp; to become distorted
股 また n 胯，两腿之间 crotch; fork
潮 しお/うしお n 潮水 tide
万人 ばんにん/ばんじん n 所有人 everybody
瞬き まばたき n,vs 眨眼 blink; blinking
傍ら かたわら n 旁边，在……之余 beside; alongside
入賞 にゅうしょう n,vs 获奖 winning a prize
再建 さいけん n,vs 重建，重整 reconstruction; rehabilitation
干し物 ほしもの n 晾晒的东西 laundry hung out to dry
脚色 きゃくしょく n,vs 改编，添油加醋 adaptation for stage or screen; embellishment
踏み込む ふみこむ v5 踏入，闯入，深入 to step into; to raid; to delve into
辿る たどる v5 沿着走，追溯 to follow a path; to trace back
配給 はいきゅう n,vs 配给，发行影片 rationing; film distribution
あっさり あっさり adv 清淡，爽快地，轻易地 lightly; readily; easily
あくどい あくどい adj-i 过于浓艳的，恶毒的 garish; unscrupulous
おまけ おまけ n 赠品，附加物 free gift; bonus
てっきり てっきり adv 原以为一定（其实并非如此） firmly but mistakenly believing
とんだ とんだ adj-pn 意外的，糟糕的 unexpected; terrible
面目 めんぼく/めんもく n 脸面，名誉 reputation; honor
獣 けもの/けだもの n 野兽 beast; wild animal
一目 ひとめ/いちもく n 一眼，一瞥 one glance
"""


def clean_form(raw):
    """Remove contextual hints, then prefer a spelling that tests kanji."""
    raw = re.sub(r"[(（][^）)]*[）)]", "", raw)
    forms = [s.strip() for s in re.split("[,、/／]", raw)]
    return next((s for s in forms if KANJI.search(s)), forms[0])


def vocabulary():
    glossary = json.loads(source("zh.json"))
    extra = {}
    for pos, group in EXTRA.items():
        for pair in group.split():
            word, zh = pair.split(":")
            extra[word] = ("n" if pos == "loans" else pos, zh, [])

    words = {}
    matches = 0
    for row in csv.DictReader(io.StringIO(source("n1.csv"))):
        word = clean_form(row["expression"])
        if not re.fullmatch("[ぁ-ゖァ-ヶー一-鿿々]+", word) or word == "サボる":
            continue
        reading = hira(clean_form(row["reading"]))
        gloss = match_gloss(word, reading, glossary.get(word, ""))
        if word in extra:
            gloss = extra.pop(word)
        elif gloss:
            matches += 1
        else:
            continue
        pos, zh, alt = gloss
        en = " ".join(html.unescape(row["meaning"]).split()).rstrip(",")
        words.setdefault(word, (reading, alt, pos, zh, en))
    if extra:
        raise ValueError(extra)
    # Some source records only list the nominal use of a verbal noun.
    for word in """上昇 了承 了解 交渉 介護 体験 入手 入浴 再生 再発 処分 出世 出産
                   削減 加工 勝利 募金 取材 向上 変革 存続 宣言 審査 対応 得点 復興
                   悪化 所属 手配 承諾 抗議 抽選 昇進 沈黙 点検 疲労 監視 緩和 補充
                   補給 補足 要望 規定 視察 設定 証言 誘導 説得 象徴 進出 進化 配置 開催""".split():
        reading, alt, _, zh, en = words[word]
        words[word] = (reading, alt, "n, vs", zh, en)
    for line in FOCUS.strip().splitlines():
        word, kana, pos, zh, en = line.split(" ", 4)
        reading, *alt = kana.split("/")
        words[word] = (reading, alt, pos.replace(",", ", "), zh, en)

    print(f"{matches} deck rows matched the Chinese glossary before deduplication and edits")
    for i, word in enumerate(sorted(words), 1):
        reading, alt, pos, zh, en = words[word]
        yield dict(id=f"ja-n1-v-{i:04}", lang="ja", level="jlpt-n1", surface=word,
                   reading=reading, alt_readings=alt, romaji=romanize(reading), pos=pos,
                   meaning_zh=zh, meaning_en=en, category=category(word), traps=traps(word, reading))

