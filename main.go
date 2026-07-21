package main

import "fmt"

// 生成多項式 X^3 + X + 1 = 1011
// 次数 r = 3 なので、CRC(余り) は 3 bit になる。
const (
	genPoly = 0b1011 // 4bit
	rBits = 3 // 生成多項式の次数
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
			sub := genPoly << (i - rBits)  // genPoly を i 桁目に合わせる
			fmt.Printf("  %0*b  (bit%d が1 → genPoly を当ててXOR)\n", total, dividend, i)
			fmt.Printf("^ %0*b\n", total, sub)
			dividend ^= sub
			fmt.Printf("  %0*b\n\n", total, dividend)

		}
	}
	return dividend & ((1 << rBits) -1) // 下位rBitsがあまり

}

// mod2rem は total ビットの値 v を生成多項式で mod-2 除算した余り(rBits)を返す
func mod2rem(v, total int) int {
	for i := total - 1; i >= rBits; i-- {
		if v&(1<<i) != 0 {
			v ^= genPoly << (i - rBits)
		}
	}
	return v & ((1 << rBits) -1)
}

func result(rem int) string {
	if rem == 0 {
			return "正常(見逃し!)"
	}
	return "エラー検出"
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
	// M0
	// fmt.Printf("生成多項式 = %04b (X^3 + X + 1)\n", genPoly)
	// fmt.Printf("次数 r     = %d bit\n", rBits)

	// M1
	// fmt.Printf("生成多項式 = %04b = %s\n\n", genPoly, poly(genPoly, 4))

	// a, b := 0b1101, 0b1011
	// fmt.Printf("a    = %04b = %s\n", a, poly(a, 4))
	// fmt.Printf("b    = %04b = %s\n", b, poly(b, 4))
	// fmt.Printf("a^b  = %04b = %s   ← GF(2) では a-b も a+b もこれ\n", a^b, poly(a^b, 4))

	// M2
	// data, dataBits := 0b1101, 4
	// fmt.Printf("データ     = %04b\n生成多項式 = %04b\n\n", data, genPoly)

	// rem := crc(data, dataBits)
	// fmt.Printf("余り(CRC) = %0*b\n", rBits, rem)

	// M3
	// data, dataBits := 0b1101, 4
	// total := dataBits + rBits

	// --- 送信側: CRC を計算してフレームを作る ---
	// crc := mod2rem(data<<rBits, total) // 0 の席をつけて割ったあまり
	// frame := data<<rBits | crc // その席にあまりをはめる
	// fmt.Printf("データ       = %0*b\n", dataBits, data)
	// fmt.Printf("CRC(余り)    = %0*b\n", rBits, crc)
	// fmt.Printf("送信フレーム = %0*b  (データ + CRC)\n\n", total, frame)

	// // --- 受信側: フレームを割って余りを確認 ---
	// check := mod2rem(frame,total)
	// fmt.Printf("受信側で割った余り = %0*b\n", rBits, check)
	// if check == 0 {
	// 		fmt.Println("→ 余り0 = 正常（エラーなし）")
	// } else {
	// 		fmt.Println("→ 余り≠0 = エラー検出！")
	// }

	// M4
	// 途中で bit4 を1つ反転させる（誤りを XOR でモデル化）
	// errBit := 4
	// received := frame ^ (1 << errBit)
	// fmt.Printf("bit%d が化けた受信 = %0*b\n", errBit, total, received)
	// rem := mod2rem(received, total)
	// fmt.Printf("受信側の余り      = %0*b → %s\n\n", rBits, rem, result(rem))

	// // 全ビット位置で1bit反転を試す
	// fmt.Println("各ビットを1つずつ反転した場合:")
	// for p := 0; p < total; p++ {
	// 		r := mod2rem(frame^(1<<p), total)
	// 		fmt.Printf("  bit%d反転 → 余り %0*b  %s\n", p, rBits, r, result(r))
	// }

	// M5
	// data, dataBits := 0b1101, 4
	// total := dataBits + rBits
	// frame := data<<rBits | mod2rem(data<<rBits, total)
	// fmt.Printf("正しいフレーム = %0*b  (生成多項式 %04b, 次数 r=%d)\n\n",
	// 		total, frame, genPoly, rBits)

	// // 長さ r 以下のバースト誤りは全位置で検出できる
	// for _, L := range []int{2, 3} {
	// 		fmt.Printf("=== 長さ%dのバースト誤り（r=3以下）===\n", L)
	// 		burst := (1 << L) - 1 // L個の連続した1
	// 		for p := 0; p+L <= total; p++ {
	// 				pattern := burst << p
	// 				rem := mod2rem(frame^pattern, total)
	// 				fmt.Printf("  誤り %0*b → 余り %0*b  %s\n", total, pattern, rBits, rem, result(rem))
	// 		}
	// 		fmt.Println()
	// }

	// // 長さ r+1 は見逃すパターンがある（誤り = 生成多項式そのもの）
	// fmt.Println("=== 長さ4のバースト誤り（r超え・見逃し例）===")
	// pattern := genPoly // 1011 = 4bit連続の誤り
	// rem := mod2rem(frame^pattern, total)
	// fmt.Printf("  誤り %0*b → 余り %0*b  %s\n", total, pattern, rBits, rem, result(rem))

	// M6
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