package app

import "Destist-Backend/pkg/util"

func (ctx *Context) InitCrypto() {
	util.Init(&util.CryptoConfig{
		Key: ctx.Config.Secret.EncryptKey,
	})
	ctx.log.Infoln("[*] Initialize utility config")
}
