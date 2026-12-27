"""Editorial selection from the pinned N1 slice, grouped by the sense practiced."""
import json

from sources import source

# Offsets refer to the N1 slice only. sources.py pins the complete file by digest.
GROUPS = {
    "逆接・譲歩": [8, 9, 10, 32, 39, 40, 59, 60, 62, 70, 71, 101, 107, 115, 117, 132,
                139, 158, 176, 199, 216, 220, 224, 226, 228, 233, 241, 243, 248],
    "原因・理由": [17, 20, 72, 75, 125, 126, 152, 191, 197],
    "目的・意図": [18, 65, 74, 103, 153, 178, 187, 218, 242],
    "限定・範囲": [38, 44, 47, 68, 77, 78, 106, 116, 118, 120, 121, 122, 123, 137,
                144, 157, 173, 183, 203, 206, 209, 231, 234, 235, 236],
    "伴随・相関": [51, 73, 85, 95, 100, 108, 110, 127, 128, 136, 195, 201, 210, 237, 240, 250],
    "程度・強調": [28, 35, 42, 48, 52, 54, 58, 64, 69, 80, 81, 84, 92, 96, 98, 113,
                134, 135, 140, 141, 142, 143, 145, 146, 147, 179, 202, 225, 227, 229, 239, 249],
    "必然・感情": [6, 7, 29, 33, 36, 45, 61, 97, 131, 148, 149, 155, 168, 172, 185, 188,
                189, 190, 215, 217, 222, 246, 247],
    "条件・仮定": [26, 49, 67, 76, 102, 104, 105, 124, 130, 160, 180, 181, 182, 196, 200, 213],
    "時間・局面": [1, 3, 4, 24, 83, 93, 94, 114, 129, 133, 150, 151, 154, 159, 162, 169,
                170, 171, 174, 186, 205, 211, 212, 238, 245],
    "古典・硬質": [21, 22, 23, 25, 31, 43, 50, 53, 79, 88, 89, 90, 99, 184, 198, 214],
}

# Independent level check only. No prose or examples from this inventory are exported.
CHECK = {
    1: "wo-motte", 3: "wo-kawakiri-ni", 4: "wo-kagiri-ni", 6: "wo-yogi-naku-sareru",
    9: "wo-mono-to-mo-sezu", 10: "wo-kaerimi-zu", 21: "bekarazu", 22: "beku-mo-nai",
    24: "ga-hayai-ka", 25: "gotoki-like", 29: "beku-shite", 40: "de-are-de-are",
    42: "naku-te-nan-de-arou", 44: "gurumi", 48: "no-ue-nai", 49: "ba-sore-made",
    60: "to-omoi-kiya", 65: "katagata-combining", 67: "tara-kiri-ga-nai", 68: "kitte-no",
    70: "koso-are", 73: "koto-nashi-ni", 78: "made-da", 79: "majiki-unacceptable",
    85: "mo-saru-koto-nagara", 92: "n-bakari", 95: "ni-soku-shite", 96: "ni-taru",
    97: "ni-taenai", 98: "ni-kataku-nai", 99: "n-ga-tame", 100: "nagara-ni",
    105: "naku-shite-wa", 106: "narade-wa-no", 107: "nara-iza-shirazu",
    108: "nari-ni-in-own-way", 114: "ni-atte", 118: "ni-itatte-wa", 121: "naritomo",
    122: "nari-nari", 123: "nashi-ni-without", 127: "ni-matsuwaru", 128: "ni-nottotte",
    129: "ni-sakigakete", 132: "to-shita-tokoro-de", 133: "ni-shite-hajimete",
    134: "ni-taeru", 135: "ni-tari-nai", 141: "ni-mo-hodo-ga-aru", 142: "ni-mo-mashite",
    144: "ni-wa-oyoba-nai", 145: "no-itari", 146: "no-kiwami", 153: "wo-kanete",
    155: "wo-kinjienai", 157: "wo-oite", 162: "ori-ni", 173: "desura",
    180: "ga-sai-go", 183: "tari-tomo", 184: "taru-mono-as-x", 187: "te-mi-se-ru",
    188: "te-shikarubeki", 190: "te-yamanai", 191: "te-mae", 195: "to-aimatte",
    199: "to-iedomo", 206: "to-itta-tokoro-da", 209: "to-iwazu-to-iwazu",
    213: "to-nareba-if-comes-to", 214: "to-sareru", 216: "tokoro-wo", 217: "tomo-arou",
    225: "to-wa", 242: "you-ni-mo-nai", 246: "zu-ni-wa-okanai", 247: "zu-ni-wa-sumanai",
}

PATTERN = {
    47: "いかなる～", 48: "この上ない～", 130: "～にかかっては／～にかかれば／～にかかると",
    26: "～いかんだ／～いかんで", 53: "～のではあるまいか", 79: "～まじき",
    99: "～んがため（に）", 157: "～をおいてほかにない", 178: "ただ～のみだ",
    203: "～という～", 237: "～わ～わで", 240: "やれ～やれ～", 245: "～ずじまい",
    246: "～ずにはおかない", 247: "～ずには済まない", 250: "～が～なら、～も～だ",
}
CONNECTION = {
    6: "動作性名詞／動詞辞書形＋こと＋を余儀なくされる",
    61: "イ形容詞＋限りだ／ナ形容詞語幹＋な＋限りだ",
    220: "動詞意向形＋とも＋動詞の否定推量形（まい）＋とも",
    20: "動詞・イ形容詞のば形＋こそ／名詞・ナ形容詞語幹＋であればこそ",
    23: "普通形（名詞・ナ形容詞の現在肯定はだを省く）＋か否か",
    26: "名詞（＋の）＋いかんだ／いかんで",
    29: "動詞辞書形＋べくして＋同じ動詞（過去形など）",
    32: "動詞・イ形容詞の普通形／名詞・ナ形容詞語幹＋だろうに",
    33: "名詞＋では済まない／動詞普通形＋のでは済まない",
    35: "重量・距離などの数量＋からある＋名詞",
    36: "動詞辞書形／名詞＋の＋嫌いがある",
    39: "名詞＋ではあるまいし／普通形＋のではあるまいし",
    47: "いかなる＋名詞（＋でも／であっても）",
    53: "普通形（名詞・ナ形容詞はな）＋のではあるまいか",
    58: "名詞＋じみた＋名詞／名詞＋じみている",
    72: "連体修飾形＋こともあって",
    75: "動詞・イ形容詞の普通形／ナ形容詞＋な／名詞＋の＋こととて",
    79: "動詞辞書形＋まじき＋名詞（特に「名詞＋にあるまじき＋名詞」）",
    84: "名詞／動詞た形＋も同然だ",
    90: "普通形（名詞・ナ形容詞はである）＋ものとして",
    92: "動詞ない形からないを除く＋んばかりに（する→せんばかりに）",
    98: "想像・理解などの名詞／動詞辞書形＋に難くない",
    99: "動詞ない形からないを除く＋んがため（に）〔する→せんがため〕",
    101: "動詞ない形＋までも",
    102: "動詞ない形＋ものでもない",
    103: "動詞ない形＋ものか",
    104: "動詞ない形＋とも限らない",
    106: "名詞＋ならではの＋名詞／名詞＋ならではだ",
    115: "名詞＋に引き換え／連体修飾形＋のに引き換え",
    123: "名詞（＋も）＋なしに／なしで",
    130: "人を表す名詞＋にかかっては／にかかれば／にかかると",
    135: "動詞辞書形／名詞＋に足らない・に足りない",
    140: "名詞＋に＋同じ名詞＋を重ねて",
    141: "名詞・ナ形容詞語幹／動詞辞書形／イ形容詞＋にもほどがある",
    152: "名詞＋をいいことに／連体修飾形＋のをいいことに",
    157: "名詞＋をおいてほかにない（人の場合はいない）",
    160: "名詞＋を前提として／連体修飾形＋ことを前提として",
    169: "動詞辞書形・た形＋そばから",
    181: "動詞たら形＋同じ動詞のた形＋で／イ形容詞かったら＋同じ形容詞のかった形＋で",
    183: "一＋助数詞＋たりとも＋否定表現",
    195: "名詞Ａ＋が＋名詞Ｂ＋と相まって",
    202: "名詞／イ形容詞＋といったらない",
    203: "名詞＋という＋同じ名詞",
    205: "期間を表す名詞＋というもの",
    218: "動詞辞書形＋ともなく／ともなしに＋同じ動詞",
    228: "名詞＋とは打って変わって／とは打って変わり",
    240: "やれ＋名詞＋だ＋やれ＋名詞＋だ＋と",
    243: "動詞意向形＋と／が＋動詞未然形（一段）・辞書形（五段）＋まいと／まいが（する→しまい）",
    246: "動詞ない形からないを除く＋ずにはおかない（する→せずにはおかない）",
    247: "動詞ない形からないを除く＋ずには済まない（する→せずには済まない）",
    248: "動詞ない形からないを除く＋ずとも（する→せずとも）",
    250: "名詞Ａ＋が＋Ａ＋なら、名詞Ｂ＋も＋Ｂ＋だ",
}


NOTES = {
    1: "公告中用具体时刻划定界限。表达手段时则常接「書面」「拍手」等名词。",
    3: "把某次演出或活动作为一系列同类事件的起点，后面通常说明如何陆续展开。",
    4: "强调到指定日期或场次为止，此后不再继续。常用于宣布引退或结束营业。",
    6: "主语承受外界压力。可把动作名词化为「～すること」，说明被迫采取的行动。",
    7: "以促成变化的事件为主语，用「に」标出被迫行动的一方。与被动式注意区分。",
    8: "多指无视他人的担心、期待或反对，叙述者往往对当事人的态度有所保留。",
    9: "把困难视作不足为惧的障碍，常含对行动者勇气或毅力的赞赏。",
    10: "强调行动时没有顾及安危、利害或后果。是「顧みない」的书面连接形式。",
    62: "前项多是花了心力的行动，后项说明努力没有换来预期的结果。",
    71: "先肯定可能出现的行为，再强烈否定相反的行为。后项多用「～ことはない」。",
    75: "常在郑重致歉或请求谅解时解释缘由，带有古雅的书面语气。",
    85: "先肯定前项，再把评价的重点放在后项，含有后者尤其值得一提之意。",
    93: "着眼于经历某一过程后达到的阶段或结果，如达成共识或走向破裂。",
    102: "双重否定表示有条件地认可可能性，语气有所保留，并非明确承诺。",
    105: "把前项视为不可缺少的条件，后面通常接否定或表示不可能的判断。",
    106: "强调只有某人或某地才具备的特色，常用于赞赏。修饰名词时加「の」。",
    113: "多接「尊敬」「注目」「検討」等评价性名词，肯定某事值得这样对待。",
    114: "突出身处的特殊时代、环境或境遇，比单纯表示地点的「で」更郑重。",
    116: "常与「から」呼应，以极端或细微的例子强调范围之广。",
    35: "接在令人吃惊的数量之后。说重量、距离用「からある」，人数常用「からいる」。",
    79: "以职业或身份应有的标准作出严厉批评。常用「～にあるまじき」直接修饰行为或言论。",
    97: "接感情名词表示感情强烈。要与「見るに堪えない」中难以忍受的意思区分。",
    99: "强调为实现重大目的而采取的行动，语气庄重。する须变为「せんがため」。",
    135: "表示不值得时常用「恐れるに足らない」。表示证据不够时多用「～には足りない」。",
    157: "断定没有第二个合适的选择。指人时用「ほかにいない」，指事物时用「ほかにない」。",
    169: "前一动作刚完成，结果就被抵消。常含无奈，往往是反复发生的事。",
    183: "用最小单位强调绝无例外，后接否定、禁止或表示绝不让步的表达。",
    195: "强调两个因素共同促成某种结果。先用「が」标出一个因素，再用「と」引入另一个。",
    203: "前后重复同一名词，强调范围内无一例外。不同于单纯介绍名称的「という」。",
    220: "用相反的两个假设说明结果相同。否定意志可用「まいとも」。",
    246: "强调某事势必引发强烈反应，也可表示一定要做到的决心。口语中也说「ないではおかない」。",
    247: "强调在情理、责任或形势的约束下必须做某事，亦可说「ないでは済まない」。",
}
MEANINGS = {
    1: ("以……为截止时间，借助……", "as of a stated time; by means of"),
    3: ("以……揭开序幕", "starting a series with"),
    4: ("到……为止，此后不再继续", "for the last time on; ending with"),
    6: ("因形势所迫而不得不……", "to have no choice but to"),
    7: ("迫使某人采取……行动", "to leave someone no choice but to"),
    8: ("不理会……，把……抛在一边", "paying no attention to"),
    9: ("不畏……，克服……继续前进", "undaunted by; in spite of"),
    10: ("不顾及……，不计……", "with no thought for"),
    97: ("不胜……，深感……", "to be overcome with a feeling"),
    99: ("为了实现……（郑重、书面）", "in order to achieve; for the sake of (literary)"),
    203: ("所有的……，每一个……", "every single; all without exception"),
    220: ("无论……还是……", "whether ... or ..."),
    250: ("两者都一样不像话", "both are as bad as each other"),
}
EXAMPLES = {
    1: ("本日をもって、窓口での受付を終了いたします。", "今天是柜台受理申请的最后一天。",
        "Today is the last day we will accept applications at the counter."),
    3: ("港町の小さな劇場を皮切りに、劇団は全国を回った。", "剧团从港口小镇的一家小剧场开始了全国巡演。",
        "The troupe toured the country, starting at a small theater in a port town."),
    4: ("祖父は今季を限りに漁をやめると決めた。", "祖父决定过了这个渔季就不再出海捕鱼。",
        "Grandfather decided to retire from fishing at the end of this season."),
    6: ("落石で登山道がふさがれ、私たちは引き返すことを余儀なくされた。",
        "落石堵住了登山道，我们被迫折返。", "Falling rocks blocked the trail and forced us to turn back."),
    7: ("原料の高騰が小さなパン屋に値上げを余儀なくさせた。", "原料价格飞涨迫使这家小面包店提价。",
        "Soaring ingredient costs forced the little bakery to raise its prices."),
    8: ("親の心配をよそに、娘は一人で世界一周の旅に出た。", "女儿不顾父母的担心，独自踏上了环球之旅。",
        "Ignoring her parents’ worries, she set off around the world alone."),
    9: ("寒さをものともせず、子どもたちは海に飛び込んだ。", "孩子们不畏严寒，跳进了海里。",
        "Undeterred by the cold, the children plunged into the sea."),
    10: ("消防士は自らの危険を顧みず、炎の中へ飛び込んだ。", "消防员不顾自身安危，冲进了火海。",
         "The firefighter rushed into the flames without regard for personal safety."),
    22: ("当時の私には、十年後の自分の姿など想像すべくもなかった。",
         "那时我根本无法想象十年后的自己会是什么样子。", "Back then I could hardly imagine myself ten years later."),
    35: ("百キロからある石を、どうやってここまで運んだのだろう。",
         "这块石头足有一百公斤重，是怎么搬到这里的呢？", "How did they get a stone weighing a full hundred kilos all the way here?"),
    96: ("彼は秘密を打ち明けるに足る人物だ。", "他是值得托付秘密的人。", "He is someone worth confiding in."),
    97: ("皆様の温かいご支援に感謝に堪えません。", "承蒙各位热情支持，我不胜感激。",
         "I am deeply grateful for your generous support."),
    131: ("十年も使った机を捨てるに忍びない。", "这张桌子用了整整十年，我不忍心扔掉。",
          "I cannot bring myself to throw out the desk I have used for ten years."),
    135: ("あの程度の揺れなら恐れるに足らない。", "那种程度的晃动不值得害怕。",
          "A tremor that slight is nothing to fear."),
    157: ("星を観測するなら、この高原をおいてほかにない。", "要观星，非这片高原莫属。",
          "There is no better place to observe the stars than this plateau."),
    186: ("犬を飼い始めてからというもの、毎朝六時には目が覚める。", "自从开始养狗，我每天早上六点就醒。",
          "Ever since I got a dog, I have woken up by six every morning."),
    195: ("夕日が川面の霧と相まって、幻想的な光景を生み出した。", "夕阳与江面上的薄雾交织，营造出梦幻般的景象。",
          "The setting sun and the mist on the river combined to create a dreamlike scene."),
    246: ("この手紙は読む人の心を揺さぶらずにはおかない。", "这封信一定会打动读者的心。",
          "This letter is bound to move anyone who reads it."),
    249: ("結婚も昇進も決まり、今年はいいことずくめだ。", "婚事和升职都定下来了，今年尽是好事。",
          "With both a wedding and a promotion lined up, this year has brought nothing but good news."),
}
# Original lessons. The first column also links the independent N1 inventory.
LESSONS = """
gatera-while|伴随・相関|～がてら|動作性名詞・動詞ます形の語幹＋がてら|顺便，借……之便|while out doing; taking the opportunity to|同一人借做某事的机会兼做另一件事。常搭配散步、买东西等外出活动。|散歩がてら、駅前の本屋をのぞいてみた。|散步时，我顺便去车站前的书店逛了逛。|While out for a walk, I stopped by the bookstore near the station.
katawara|伴随・相関|～かたわら|動詞辞書形／名詞＋の＋かたわら|在从事……之余|alongside one's main occupation|多指长期并行的两项活动，前项是本职或主要活动。|姉は病院で働くかたわら、夜間大学で法律を学んでいる。|姐姐在医院工作的同时，还在夜大学法律。|My sister studies law at night school alongside her hospital job.
nari-as-soon-as|時間・局面|～なり|動詞辞書形＋なり|刚一……就……|as soon as; immediately upon|多为同一主语接连做出两个动作，后一个动作往往出人意料。|弟は玄関を入るなり、床に座り込んだ。|弟弟一进门就瘫坐在地上。|My brother slumped to the floor the moment he came in.
u-mono-nara|条件・仮定|～ようものなら|動詞意向形＋ものなら|万一……可就……|if one were ever to|提出极端假设，后面多接令人担忧的严重后果。|この山で道に迷おうものなら、命にかかわる。|在这座山里万一迷了路，就会有生命危险。|Getting lost on this mountain could cost you your life.
ni-kangamite|原因・理由|～に鑑みて|名詞＋に鑑みて|鉴于，考虑到|in light of; considering|常把先例或现状作为作出正式决定的依据，助词用「に」。|昨年の混雑に鑑みて、今年は入場時間を分けた。|鉴于去年的拥挤情况，今年实行了分时入场。|In light of last year's crowds, we staggered admission times this year.
ikan-ni-yorazu|逆接・譲歩|～いかんによらず|名詞（＋の）＋いかんによらず|不论……如何|irrespective of|用于宣布统一处理的原则，强调结果不受某项条件影响。|試合の結果いかんによらず、監督は今季で退任する。|无论比赛结果如何，教练本赛季结束后都会卸任。|The coach will step down at the end of the season regardless of the result.
wo-shirime-ni|逆接・譲歩|～を尻目に|名詞＋を尻目に|不顾，撇下……不管|paying no heed to; leaving behind|可描写对旁人置之不理，也可描写把竞争者远远甩在身后。|苦戦する他社を尻目に、わが社は売り上げを伸ばした。|其他公司苦苦挣扎之际，我们公司的销售额却在增长。|Our sales rose while competitors struggled.
zu-mogana|古典・硬質|～ずもがな|動詞ない形のないを除く＋ずもがな（する→せずもがな）|本不必……，不说也罢|better left undone; needless to say|常用「言わずもがな」。修饰「こと」时可指本不该说的多余话。|つい言わずもがなのことを言ってしまった。|我一不留神就说了本不该说的话。|I blurted out something better left unsaid.
te-habakaranai|程度・強調|～てはばからない|動詞て形＋はばからない|毫不顾忌地，公然|to have no qualms about|常用「言ってはばからない」描写无所顾忌的断言，可含批评。|彼は自分こそが適任だと言ってはばからない。|他毫不避讳地说自己才是最合适的人选。|He has no qualms about declaring himself the right person for the job.
ni-aki-tarazu|必然・感情|～に飽き足らず|名詞＋に飽き足らず|不满足于……|not content with|表示已有的成果仍不能使人满足，后接进一步的追求或行动。|彼女は国内での成功に飽き足らず、海外にも店を開いた。|她不满足于在国内取得的成功，又在海外开了店。|Not content with success at home, she opened a shop abroad.
"""


def connection(text):
    for cn, jp in (("句子普通形", "普通形"), ("句子", "文"), ("动词", "動詞"), ("名词", "名詞"),
                   ("辞书", "辞書"), ("词干", "語幹"), ("语干", "語幹"), ("形容词", "形容詞"),
                   ("去ます", "の語幹"), ("去ない", "からないを除く"), ("数量词", "数量詞"),
                   ("疑问词", "疑問詞"), (" + ", "＋"), (" / ", "／"), ("/", "／")):
        text = text.replace(cn, jp)
    return text


def grammar():
    cards = [c for c in json.loads(source("cards.json")) if c["jlptLevel"] == "N1"]
    reference = {g["id"] for g in json.loads(source("check.json"))["grammar_points"]
                 if g["level"] == "N1"}
    groups = {i: group for group, rows in GROUPS.items() for i in rows}
    lessons = [line.split("|") for line in LESSONS.strip().splitlines()]
    links = set(CHECK.values()) | {row[0] for row in lessons}
    if links - reference or CHECK.keys() - groups.keys():
        raise ValueError("N1 inventory differs from the editorial crosswalk")
    print(f"{len(links)} N1 grammar points cross-checked against the second inventory")
    for i in sorted(groups):
        card = cards[i]
        pattern = PATTERN.get(i, "～" + card["title"].replace(" / ", "／～"))
        rule = CONNECTION.get(i, connection(card["structure"]))
        zh, en = MEANINGS.get(i, (card["meaningZh"], card["meaningEn"]))
        jp, cn, eng = EXAMPLES.get(i, (card["exampleJp"], card["exampleZh"], card["exampleEn"]))
        yield pattern, rule, zh, en, groups[i], NOTES.get(i, card["usageNoteZh"]), jp, cn, eng
    for _, group, pattern, rule, zh, en, note, jp, cn, eng in lessons:
        yield pattern, rule, zh, en, group, note, jp, cn, eng


def grammar_rows():
    for i, (pattern, rule, zh, en, group, note, jp, cn, eng) in enumerate(grammar(), 1):
        yield dict(id=f"ja-n1-g-{i:03}", lang="ja", level="jlpt-n1", pattern=pattern,
                   connection=rule, meaning_zh=zh, meaning_en=en, group=group, nuance=note,
                   examples=[dict(jp=jp, zh=cn, en=eng)])

