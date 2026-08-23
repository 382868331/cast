package cast

type TYPECastOwnedCache struct{ values map[string][]byte }
func NEWCastOwnedCache()*TYPECastOwnedCache{return &TYPECastOwnedCache{values:map[string][]byte{}}}
func (c *TYPECastOwnedCache) Put(k string,v []byte){c.values[k]=v}
func (c *TYPECastOwnedCache) Get(k string)[]byte{return c.values[k]}
