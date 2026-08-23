package cast

type TYPECastOwnedCache struct{ values map[string][]byte }
func NEWCastOwnedCache()*TYPECastOwnedCache{return &TYPECastOwnedCache{values:map[string][]byte{}}}
func (c *TYPECastOwnedCache) Put(k string,v []byte){c.values[k]=append([]byte(nil),v...)}
func (c *TYPECastOwnedCache) Get(k string)[]byte{
	v,ok:=c.values[k];if !ok{return nil}
	return append([]byte(nil),v...)
}
