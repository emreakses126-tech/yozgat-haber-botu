// Yozgat Haber Botu - bulut surumu. GitHub Actions her calistirdiginda bir kez
// kontrol eder, yeni Yozgat haberlerini Telegram kanalina gonderir ve
// gorulen.txt'yi gunceller (depoya geri yazilir).
package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

const gorulenDosyasi = "gorulen.txt"

var telegramAPI = "https://api.telegram.org"

var (
	gorulen = map[string]bool{}
	sira    []string
)

func ekle(k string) {
	if k != "" && !gorulen[k] {
		gorulen[k] = true
		sira = append(sira, k)
	}
}

func oku() bool {
	b, err := os.ReadFile(gorulenDosyasi)
	if err != nil {
		return false
	}
	for _, s := range strings.Split(string(b), "\n") {
		ekle(strings.TrimSpace(s))
	}
	return len(sira) > 0
}

func yaz() error {
	liste := sira
	if len(liste) > 6000 {
		var isaret []string
		for _, k := range liste {
			if strings.HasPrefix(k, "k:") {
				isaret = append(isaret, k)
			}
		}
		liste = append(isaret, liste[len(liste)-6000:]...)
	}
	return os.WriteFile(gorulenDosyasi, []byte(strings.Join(liste, "\n")+"\n"), 0644)
}

func gonder(anahtar, kanal, metin string) error {
	y, err := istemci.PostForm(telegramAPI+"/bot"+anahtar+"/sendMessage", url.Values{
		"chat_id": {kanal},
		"text":    {metin},
	})
	if err != nil {
		return err
	}
	defer y.Body.Close()
	var c struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	_ = json.NewDecoder(y.Body).Decode(&c)
	if !c.OK {
		return fmt.Errorf("Telegram HTTP %d: %s", y.StatusCode, c.Description)
	}
	return nil
}

func main() {
	anahtar := strings.TrimSpace(os.Getenv("TELEGRAM_TOKEN"))
	kanal := strings.TrimSpace(os.Getenv("TELEGRAM_KANAL"))
	if anahtar == "" || kanal == "" {
		fmt.Println("TELEGRAM_TOKEN ya da TELEGRAM_KANAL eksik (Settings > Secrets and variables > Actions).")
		os.Exit(1)
	}
	dosyaVar := oku()

	var tum []haber
	for _, k := range []struct {
		ad     string
		f      func() ([]haber, error)
		isaret string
	}{{"AA", aaHaberleri, "k:aa"}, {"İHA", ihaHaberleri, "k:iha"}, {"Google Haberler", googleHaberleri, "k:google2"}} {
		l, err := k.f()
		if err != nil {
			fmt.Println(k.ad, "okunamadı:", err)
			continue
		}
		fmt.Printf("%s: %d haber\n", k.ad, len(l))
		if !gorulen[k.isaret] {
			// Kaynak ilk kez okunuyor: mevcut haberleri gondermeden kaydet.
			for _, h := range l {
				ekle(h.Kimlik)
				ekle(baslikAnahtari(h.Baslik))
			}
			ekle(k.isaret)
			fmt.Printf("%s ilk kez okundu, %d haber kaydedildi\n", k.ad, len(l))
		}
		tum = append(tum, l...)
	}

	var yeni []haber
	tekrar := map[string]bool{}
	for _, h := range tum {
		ba := baslikAnahtari(h.Baslik)
		if gorulen[h.Kimlik] || gorulen[ba] || tekrar[ba] {
			ekle(h.Kimlik)
			continue
		}
		tekrar[ba] = true
		yeni = append(yeni, h)
	}
	if !dosyaVar {
		for _, h := range yeni {
			ekle(h.Kimlik)
			ekle(baslikAnahtari(h.Baslik))
		}
		yeni = nil
	}

	fmt.Printf("%d yeni haber\n", len(yeni))
	hata := false
	for _, h := range yeni {
		ust := "📰 Yozgat · " + h.Ajans
		if h.Saat != "" {
			ust += " · " + h.Saat
		}
		if err := gonder(anahtar, kanal, ust+"\n"+h.Baslik+"\n"+h.Baglanti); err != nil {
			fmt.Println("Gönderilemedi:", err)
			hata = true
			break // kalanlar bir sonraki calismada denenir
		}
		ekle(h.Kimlik)
		ekle(baslikAnahtari(h.Baslik))
		time.Sleep(1200 * time.Millisecond)
	}
	if err := yaz(); err != nil {
		fmt.Println("gorulen.txt yazılamadı:", err)
		os.Exit(1)
	}
	if hata {
		os.Exit(1)
	}
}
