# handson-crc

CRC（巡回冗長検査）を Go で手を動かして理解するハンズオン。
応用情報の過去問対策。parity / xor ハンズオンの続き。

## 全体像

| 手法 | 冗長ビット | 中身 | できること |
|---|---|---|---|
| パリティ | 1 bit | 全体の XOR | 奇数個誤り検出 |
| 二次元パリティ | 行+列 | 交点で位置特定 | 1bit 訂正 |
| **CRC** | **r bit** | **生成多項式で割った余り** | **バースト誤りに強い検出** |

CRC の計算は **GF(2) 上の多項式の割り算**。その足し算・引き算は繰り上がり無しの **XOR**（xor ハンズオンの続き）。
「割り算」といっても筆算の各ステップは XOR だけ、が核心。

生成多項式はこのハンズオンでは **X³ + X + 1 = `1011`**（4bit, 次数 r=3）を使う。

## モジュール構成

- **M0** 環境構築（このファイル + go.mod）
- **M1** ビット列を多項式とみなす／GF(2) の減算 = XOR
- **M2** mod-2 除算を1ステップずつ → データに0を付けて生成多項式で割り、**余り = CRC**
- **M3** 送信フレーム = データ+CRC を作り、受信側で「割り切れる（余り0）」を確認
- **M4** 1bit 誤りを注入 → 余り≠0 で検出
- **M5** バースト誤り → CRC が強い理由を実測
- **M6** 見逃すケース（誤りパターンが生成多項式の倍数）= サイレント破損

進め方: 写経スタイル（コードは README/ターミナルで提示、本人が main.go に打ち込む）。1モジュールずつ実行して出力を解説。

---

## Module 0: 環境構築

生成多項式などの定数を表示するだけの最小プログラム。まず `go run .` が通ることを確認する。

```go
package main

import "fmt"

// 生成多項式 X^3 + X + 1 = 1011
// 次数 r = 3 なので、CRC(余り) は 3 bit になる。
const (
	genPoly = 0b1011 // 4 bit
	rBits   = 3      // 生成多項式の次数（= 余りのビット数）
)

func main() {
	fmt.Printf("生成多項式 = %04b (X^3 + X + 1)\n", genPoly)
	fmt.Printf("次数 r     = %d bit\n", rBits)
}
```

### 実行

```
go run .
```

### 期待出力

```
生成多項式 = 1011 (X^3 + X + 1)
次数 r     = 3 bit
```

---

## Module 1: ビット列 = 多項式、引き算 = XOR

ビット列 `1101` は多項式 X³ + X² + 1 を表す（各桁が Xⁿ の係数）。
CRC は「係数が 0/1 だけの多項式の世界（GF(2)）」で計算する。この世界では:

- 係数は 0 か 1 のみ。1 + 1 = 0（繰り上がらない）。
- だから **足し算も引き算も XOR** と同じ。`a - b` も `a + b` も `a ^ b`。

筆算の割り算では毎ステップ「引き算」をするが、それが全部 XOR になる、というのが CRC のカラクリ。

```go
package main

import "fmt"

const (
	genPoly = 0b1011 // 4 bit
	rBits   = 3      // 生成多項式の次数（= 余りのビット数）
)

// poly はビット列を X の多項式表記に変える（表示用）。
// width は表示する桁数（最上位の指数 = width-1）。
func poly(bits, width int) string {
	terms := ""
	for i := width - 1; i >= 0; i-- {
		if bits&(1<<i) != 0 {
			if terms != "" {
				terms += " + "
			}
			switch i {
			case 0:
				terms += "1"
			case 1:
				terms += "X"
			default:
				terms += fmt.Sprintf("X^%d", i)
			}
		}
	}
	if terms == "" {
		return "0"
	}
	return terms
}

func main() {
	fmt.Printf("生成多項式 = %04b = %s\n\n", genPoly, poly(genPoly, 4))

	a, b := 0b1101, 0b1011
	fmt.Printf("a    = %04b = %s\n", a, poly(a, 4))
	fmt.Printf("b    = %04b = %s\n", b, poly(b, 4))
	fmt.Printf("a^b  = %04b = %s   ← GF(2) では a-b も a+b もこれ\n", a^b, poly(a^b, 4))
}
```

### 実行 / 期待出力

```
go run .
```

```
生成多項式 = 1011 = X^3 + X + 1

a    = 1101 = X^3 + X^2 + 1
b    = 1011 = X^3 + X + 1
a^b  = 0110 = X^2 + X   ← GF(2) では a-b も a+b もこれ
```

---

## Module 2: mod-2 除算で CRC（余り）を求める【核心】

CRC の作り方は3ステップ:

1. データ `D` の後ろに **0 を r 個**付ける（= 多項式的には D に X^r を掛ける）。r 個の 0 は、あとで余りを入れる「席」。
2. それを生成多項式 `G` で **mod-2 除算**（各ステップ XOR）。
3. 出てきた **余り（r bit）が CRC**。

筆算のルール:「今見ている一番上の桁が **1 なら** genPoly を桁を揃えて XOR、**0 なら** 何もせず次の桁へ」。これを最上位から r 桁手前まで繰り返すと、下位 r bit に余りが残る。

データ `D = 1101`、生成多項式 `G = 1011`（r=3）でやってみる。

```go
package main

import "fmt"

const (
	genPoly = 0b1011 // 4 bit
	rBits   = 3      // 生成多項式の次数（= 余りのビット数）
)

// crc は data(dataBits ビット) の CRC を mod-2 除算で求める。
// 各ステップの XOR を表示する。
func crc(data, dataBits int) int {
	dividend := data << rBits // 後ろに 0 を rBits 個 = D * X^r
	total := dataBits + rBits

	fmt.Printf("被除数 = %0*b  (データ %0*b の後ろに 0 を %d 個)\n\n",
		total, dividend, dataBits, data, rBits)

	// 最上位から rBits 手前まで。i 桁目が 1 なら genPoly を当ててXOR。
	for i := total - 1; i >= rBits; i-- {
		if dividend&(1<<i) != 0 {
			sub := genPoly << (i - rBits) // genPoly を i 桁目に合わせる
			fmt.Printf("  %0*b  (bit%d が1 → genPoly を当ててXOR)\n", total, dividend, i)
			fmt.Printf("^ %0*b\n", total, sub)
			dividend ^= sub
			fmt.Printf("  %0*b\n\n", total, dividend)
		}
	}
	return dividend & ((1 << rBits) - 1) // 下位 rBits が余り
}

func main() {
	data, dataBits := 0b1101, 4
	fmt.Printf("データ     = %04b\n生成多項式 = %04b\n\n", data, genPoly)

	rem := crc(data, dataBits)
	fmt.Printf("余り(CRC) = %0*b\n", rBits, rem)
}
```

### 実行 / 期待出力

```
go run .
```

```
データ     = 1101
生成多項式 = 1011

被除数 = 1101000  (データ 1101 の後ろに 0 を 3 個)

  1101000  (bit6 が1 → genPoly を当ててXOR)
^ 1011000
  0110000

  0110000  (bit5 が1 → genPoly を当ててXOR)
^ 0101100
  0011100

  0011100  (bit4 が1 → genPoly を当ててXOR)
^ 0010110
  0001010

  0001010  (bit3 が1 → genPoly を当ててXOR)
^ 0001011
  0000001

余り(CRC) = 001
```

---

## Module 3: 送信フレームを作り、受信側で余り0を確認

M2 で余り（CRC）= `001` が求まった。あとは:

- **送信側**: データの後ろ（空けておいた0の席）に CRC を入れて **フレーム = `1101` + `001` = `1101001`** を送る。
- **受信側**: 届いたフレームを生成多項式で割り、**余り0なら正常**。

M2 の割り算を関数 `mod2rem` に切り出して、CRC計算にも受信チェックにも同じ関数を使い回す。

```go
package main

import "fmt"

const (
	genPoly = 0b1011
	rBits   = 3
)

// mod2rem は total ビットの値 v を生成多項式で mod-2 除算した余り(rBits)を返す。
func mod2rem(v, total int) int {
	for i := total - 1; i >= rBits; i-- {
		if v&(1<<i) != 0 {
			v ^= genPoly << (i - rBits)
		}
	}
	return v & ((1 << rBits) - 1)
}

func main() {
	data, dataBits := 0b1101, 4
	total := dataBits + rBits

	// --- 送信側: CRC を計算してフレームを作る ---
	crc := mod2rem(data<<rBits, total) // 0の席を付けて割った余り
	frame := data<<rBits | crc         // その席に余りをはめる
	fmt.Printf("データ       = %0*b\n", dataBits, data)
	fmt.Printf("CRC(余り)    = %0*b\n", rBits, crc)
	fmt.Printf("送信フレーム = %0*b  (データ + CRC)\n\n", total, frame)

	// --- 受信側: フレームを割って余りを確認 ---
	check := mod2rem(frame, total)
	fmt.Printf("受信側で割った余り = %0*b\n", rBits, check)
	if check == 0 {
		fmt.Println("→ 余り0 = 正常（エラーなし）")
	} else {
		fmt.Println("→ 余り≠0 = エラー検出！")
	}
}
```

### 実行 / 期待出力

```
go run .
```

```
データ       = 1101
CRC(余り)    = 001
送信フレーム = 1101001  (データ + CRC)

受信側で割った余り = 000
→ 余り0 = 正常（エラーなし）
```

---

## Module 4: 1bit 化けさせてエラー検出

誤りは `受信 = 送信 ^ 誤りパターン` でモデル化する（parity ハンズオンと同じ）。
`1 << p` を XOR すれば p 桁目のビットが反転する。

正しいフレーム `1101001` の途中を1bit反転させると、割り切れなくなって**余りが0でなくなる** = エラー検出。
さらに全ビット位置で試すと、**どの1bit誤りも必ず検出できる**ことが分かる。

```go
package main

import "fmt"

const (
	genPoly = 0b1011
	rBits   = 3
)

func mod2rem(v, total int) int {
	for i := total - 1; i >= rBits; i-- {
		if v&(1<<i) != 0 {
			v ^= genPoly << (i - rBits)
		}
	}
	return v & ((1 << rBits) - 1)
}

func result(rem int) string {
	if rem == 0 {
		return "正常(見逃し!)"
	}
	return "エラー検出"
}

func main() {
	data, dataBits := 0b1101, 4
	total := dataBits + rBits

	crc := mod2rem(data<<rBits, total)
	frame := data<<rBits | crc
	fmt.Printf("正しい送信フレーム = %0*b\n\n", total, frame)

	// 途中で bit4 を1つ反転させる（誤りを XOR でモデル化）
	errBit := 4
	received := frame ^ (1 << errBit)
	fmt.Printf("bit%d が化けた受信 = %0*b\n", errBit, total, received)
	rem := mod2rem(received, total)
	fmt.Printf("受信側の余り      = %0*b → %s\n\n", rBits, rem, result(rem))

	// 全ビット位置で1bit反転を試す
	fmt.Println("各ビットを1つずつ反転した場合:")
	for p := 0; p < total; p++ {
		r := mod2rem(frame^(1<<p), total)
		fmt.Printf("  bit%d反転 → 余り %0*b  %s\n", p, rBits, r, result(r))
	}
}
```

### 実行 / 期待出力

```
go run .
```

```
正しい送信フレーム = 1101001

bit4 が化けた受信 = 1111001
受信側の余り      = 110 → エラー検出

各ビットを1つずつ反転した場合:
  bit0反転 → 余り 001  エラー検出
  bit1反転 → 余り 010  エラー検出
  bit2反転 → 余り 100  エラー検出
  bit3反転 → 余り 011  エラー検出
  bit4反転 → 余り 110  エラー検出
  bit5反転 → 余り 111  エラー検出
  bit6反転 → 余り 101  エラー検出
```

---

## Module 5: バースト誤り検出（CRC の強み）

バースト誤り = 連続した複数ビットがまとめて化ける誤り。`(1<<L)-1` は L 個並んだ1（例: L=3 → `111`）。これを `<< p` して XOR すれば、p 桁目から L ビット連続で反転する。

定理: **次数 r の生成多項式は、長さ r 以下のバースト誤りを 100% 検出する**。r=3 なので長さ3以下は全滅せず必ず検出。長さ r+1 以上には見逃すパターンが存在する（誤りパターンが生成多項式の倍数のとき）。

```go
package main

import "fmt"

const (
	genPoly = 0b1011
	rBits   = 3
)

func mod2rem(v, total int) int {
	for i := total - 1; i >= rBits; i-- {
		if v&(1<<i) != 0 {
			v ^= genPoly << (i - rBits)
		}
	}
	return v & ((1 << rBits) - 1)
}

func result(rem int) string {
	if rem == 0 {
		return "見逃し!"
	}
	return "検出"
}

func main() {
	data, dataBits := 0b1101, 4
	total := dataBits + rBits
	frame := data<<rBits | mod2rem(data<<rBits, total)
	fmt.Printf("正しいフレーム = %0*b  (生成多項式 %04b, 次数 r=%d)\n\n",
		total, frame, genPoly, rBits)

	// 長さ r 以下のバースト誤りは全位置で検出できる
	for _, L := range []int{2, 3} {
		fmt.Printf("=== 長さ%dのバースト誤り（r=3以下）===\n", L)
		burst := (1 << L) - 1 // L個の連続した1
		for p := 0; p+L <= total; p++ {
			pattern := burst << p
			rem := mod2rem(frame^pattern, total)
			fmt.Printf("  誤り %0*b → 余り %0*b  %s\n", total, pattern, rBits, rem, result(rem))
		}
		fmt.Println()
	}

	// 長さ r+1 は見逃すパターンがある（誤り = 生成多項式そのもの）
	fmt.Println("=== 長さ4のバースト誤り（r超え・見逃し例）===")
	pattern := genPoly // 1011 = 4bit連続の誤り
	rem := mod2rem(frame^pattern, total)
	fmt.Printf("  誤り %0*b → 余り %0*b  %s\n", total, pattern, rBits, rem, result(rem))
}
```

### 実行 / 期待出力

```
go run .
```

```
正しいフレーム = 1101001  (生成多項式 1011, 次数 r=3)

=== 長さ2のバースト誤り（r=3以下）===
  誤り 0000011 → 余り 011  検出
  誤り 0000110 → 余り 110  検出
  誤り 0001100 → 余り 111  検出
  誤り 0011000 → 余り 101  検出
  誤り 0110000 → 余り 001  検出
  誤り 1100000 → 余り 010  検出

=== 長さ3のバースト誤り（r=3以下）===
  誤り 0000111 → 余り 111  検出
  誤り 0001110 → 余り 101  検出
  誤り 0011100 → 余り 001  検出
  誤り 0111000 → 余り 010  検出
  誤り 1110000 → 余り 100  検出

=== 長さ4のバースト誤り（r超え・見逃し例）===
  誤り 0001011 → 余り 000  見逃し!
```

---

## Module 6: なぜ見逃すのか（誤り = 生成多項式の倍数）＋総括

`受信 = 送信 ^ 誤り`。送信フレームは生成多項式 G で割り切れる（余り0）。割り算は XOR について分配できるので:

```
受信 mod G = (送信 ^ 誤り) mod G = (送信 mod G) ^ (誤り mod G) = 0 ^ (誤り mod G) = 誤り mod G
```

つまり **受信側の余り = 「誤りパターンだけを G で割った余り」**。
これが 0 になる = 見逃す のは、**誤りパターンが G の倍数のときだけ**。逆に言えば G の倍数でない誤りは全部検出できる。

全128通り（0以外127通り）の誤りを総当たりし、見逃す15通りが**ちょうど G=1011 の倍数**であることを確認する。

```go
package main

import "fmt"

const (
	genPoly = 0b1011
	rBits   = 3
)

func mod2rem(v, total int) int {
	for i := total - 1; i >= rBits; i-- {
		if v&(1<<i) != 0 {
			v ^= genPoly << (i - rBits)
		}
	}
	return v & ((1 << rBits) - 1)
}

// mod2mul は GF(2) 上の掛け算（繰り上がりなし＝シフトとXOR）。
func mod2mul(a, b int) int {
	p := 0
	for b > 0 {
		if b&1 != 0 {
			p ^= a
		}
		a <<= 1
		b >>= 1
	}
	return p
}

func main() {
	total := 7

	// (1) 全誤りパターンを総当たり: 見逃す(余り0)を数える
	detected, missed := 0, 0
	for e := 1; e < (1 << total); e++ {
		if mod2rem(e, total) == 0 {
			missed++
		} else {
			detected++
		}
	}
	fmt.Printf("7bitの誤りパターン全%d通り(0以外):\n", (1<<total)-1)
	fmt.Printf("  検出できる = %d\n  見逃す     = %d\n\n", detected, missed)

	// (2) 見逃すパターン = 生成多項式の倍数、を確認
	fmt.Println("見逃すパターン（= 生成多項式 1011 の倍数）:")
	for q := 1; mod2mul(genPoly, q) < (1 << total); q++ {
		m := mod2mul(genPoly, q)
		fmt.Printf("  1011 × %04b = %0*b  (余り %0*b)\n",
			q, total, m, rBits, mod2rem(m, total))
	}
}
```

### 実行 / 期待出力

```
go run .
```

```
7bitの誤りパターン全127通り(0以外):
  検出できる = 112
  見逃す     = 15

見逃すパターン（= 生成多項式 1011 の倍数）:
  1011 × 0001 = 0001011  (余り 000)
  1011 × 0010 = 0010110  (余り 000)
  1011 × 0011 = 0011101  (余り 000)
  1011 × 0100 = 0101100  (余り 000)
  1011 × 0101 = 0100111  (余り 000)
  1011 × 0110 = 0111010  (余り 000)
  1011 × 0111 = 0110001  (余り 000)
  1011 × 1000 = 1011000  (余り 000)
  1011 × 1001 = 1010011  (余り 000)
  1011 × 1010 = 1001110  (余り 000)
  1011 × 1011 = 1000101  (余り 000)
  1011 × 1100 = 1110100  (余り 000)
  1011 × 1101 = 1111111  (余り 000)
  1011 × 1110 = 1100010  (余り 000)
  1011 × 1111 = 1101001  (余り 000)
```

## 総まとめ

- CRC = データを生成多項式で mod-2 除算（各ステップ XOR）した**余り**を付けて送る誤り検出方式。
- 送信フレームは G で**割り切れる数**に作られる。受信側は割って**余り0か**だけ見る。
- 受信側の余り = **誤りパターンを G で割った余り**。見逃すのは誤りが **G の倍数**のときだけ。
- 検出力（次数 r の生成多項式）:
  - すべての**1bit誤り**を検出（G が2項以上なら）。
  - すべての**長さ r 以下のバースト誤り**を検出。
  - G が `(X+1)` を因数に持てば、すべての**奇数個ビット誤り**を検出（パリティ相当を内包）。
- パリティ（1bit・偶数個誤りを見逃す）より遥かに強く、固定長の冗長ビットで長いデータを守れる。
- 生成多項式の選び方（既約性・(X+1)因数など）で検出力が決まる。実用は CRC-16 / CRC-32。

