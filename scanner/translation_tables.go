package scanner

import (
	"fmt"
	"strings"
)

type TranslationTable map[byte]rune

// this is when using the default Hercules codepage.
// TODO: compare against original, test!
func fillDefault(tt TranslationTable) {
	tt[0x5e] = '\u00ac' // EBCDIC B0  →  ^  →  ¬
	tt[0xd6] = '\u00a2' // EBCDIC EC  →  Ö  →  ¢
	tt[0xd7] = '\u007c' // EBCDIC BF  →  ×  →  |
	tt[0x9b] = '\u005e' // EBCDIC 3B  →  control(0x9B)  →  ^
}

// CP819 matches ISO-8519, so no work needed
func fillCP819(tt TranslationTable) {
}

// CP819, but we want the box drawing
func fillCP819TN(tt TranslationTable) {
	tt[0x5d] = '\u2518' // EBCDIC BD → ] → ┘
	tt[0xb3] = '\u2502' // EBCDIC B0 → ³ → │
	tt[0xaf] = '\u2510' // EBCDIC BC → ¯ → ┐
	tt[0xbf] = '\u2514' // EBCDIC AB → ¿ → └
	tt[0xd0] = '\u250c' // EBCDIC AC → Ð → ┌
	tt[0xd7] = '\u2500' // EBCDIC BF → × → ─
}

func MakeAndPopulateTranslationTable(translationTableName string) (TranslationTable, error) {
	var err error

	err = nil

	tt := make(TranslationTable)
	if translationTableName == "" {
		fillDefault(tt)
	} else if strings.ToLower(translationTableName) == "cp819" {
		fillCP819(tt)
	} else if strings.ToLower(translationTableName) == "cp819-tn" {
		fillCP819(tt)
		fillCP819TN(tt)
	} else {
		fillDefault(tt)
		err = fmt.Errorf("invalid translation table `%s`", translationTableName)
	}

	return tt, err
}
