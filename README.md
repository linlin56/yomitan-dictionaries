# yomitan-dictionaries

Dictionaries for [Yomitan](https://github.com/yomidevs/yomitan), built from open data and updated on their own.

For now, there is Taigi (Taiwanese Hokkien). More languages may come later.

## Why this project?
The goal is to provide quality yomitan dictionaries for languages with less ressources available.

## Taigi dictionaries

There are two dictionaries. Install the one in the language you want to read definitions in, or both.

| Dictionary | Definitions in | Download |
| --- | --- | --- |
| Taigi English | English | [linlin56-taigi-en.zip](https://github.com/linlin56/yomitan-dictionaries/releases/latest/download/linlin56-taigi-en.zip) |
| Taigi 華語 | Mandarin | [linlin56-taigi-zh.zip](https://github.com/linlin56/yomitan-dictionaries/releases/latest/download/linlin56-taigi-zh.zip) |

What they do:

- You can look up a word in Tâi-lô, in POJ, without tone marks, or in hanji.
- Without tone marks, hyphens are optional (`tng-khi` or `tngkhi`), and the POJ `ⁿ` can be typed `nn`.
- Each word shows its Tâi-lô, its POJ and its hanji when one is known.
- Example sentences are under their word, with their translation.
- The most common words come first. Literary readings of a character have a "literary" tag.

### Install

1. Download the zip.
2. In Yomitan, open Settings, then Dictionaries, then Import, and choose the zip.

Yomitan can check for new versions: in the dictionary list, use "Check for updates".

### Hanji

The Maryknoll and Embree dictionaries write Taigi words in romanization only. Their Chinese column is a Mandarin translation, not the Taigi hanji. So the hanji come from other open sources, matched by the Tâi-lô spelling. About half of the words get one. When the sources do not agree, the word gets no hanji rather than a wrong one.
This may change in the future when I figure out a complete source or a way to choose them.

## Sources and licences

The dictionaries are under **CC BY-NC-SA 3.0 TW**: you can share and adapt them, but not for commercial use, and you must keep the same licence.

Definitions:

- The Maryknoll Taiwanese-English Dictionary (1976), Maryknoll Language Service Center, CC BY-NC-SA 3.0 TW.
- A Dictionary of Southern Min (1973), Bernard L. M. Embree, CC BY-NC-SA 3.0 TW.
- iTaigi 華台對照典 (Mandarin dictionary only), iTaigi contributors, CC0.

Hanji:

- iTaigi 華台對照典, CC0.
- 台日大辭典 (台譯版, 林俊育) and 甘字典, CC BY-NC-SA 3.0 TW.
- [taigikeyboard community dictionary](https://github.com/taigikeyboard/community-dictionary): community entries CC0; 建中's 輸入法詞庫增補 lists CC BY 4.0; 公視台語台 台語新詞辭庫 CC BY 4.0; 國立臺灣工藝研究發展中心 臺灣台語工藝詞庫 CC BY-NC 4.0.

The Maryknoll, Embree, iTaigi, 台日大辭典 and 甘字典 data come from [ChhoeTaigiDatabase](https://github.com/ChhoeTaigi/ChhoeTaigiDatabase). The labels of Embree's abbreviations come from the Embree dictionary's own list.

The lookup without hyphens and the completion of shortened variants were inspired by [taigi-yomitan](https://github.com/rodrigo-suarezmajor/taigi-yomitan).

Many thanks to all of these projects.

## Build it yourself

You need golang 1.25 or newer, and git.

```sh
go run ./cmd/yomitan-dicts fetch
go run ./cmd/yomitan-dicts build
```

`fetch` downloads the sources into `input/`. If a source changed its licence, it stops: read the new licence, then run `fetch -accept-licenses`. `build` writes the zips and a report into `dist/`.

## Licence of the code

The code is under the [MIT licence](LICENSE). The dictionaries are not! See above.
