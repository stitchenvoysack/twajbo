// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package scalping

import strategy "github.com/bmf-san/gogocoin/pkg/strategy"

func init() {
	strategy.Register("scalping", func() strategy.Strategy {
		return NewDefault()
	})
}
