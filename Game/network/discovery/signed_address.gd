extends RefCounted
# This file checks the publisher's signature before any player credentials are sent.
const PUBLIC_KEY := """-----BEGIN PUBLIC KEY-----
MIIBojANBgkqhkiG9w0BAQEFAAOCAY8AMIIBigKCAYEAxKswCBAwQObaJeAVhF6C
7HWP6mHPlO68a4LbtOJ0Gwv68TTS0CUxCDspX4dVAunPdtVF5xTPcXuJunmd/fUM
opJYAYhw3ADEfaf+4kg9RfPsofSKdAeIU1TLm60SDKhtW20I7IS1LRfFYCzQqnrt
IJ3V3zV/kvazUyCBgTqvmpP0zuNhxoVZN2hnh1bbdWKaPx2A4VEhqMxxrfJ5tv7p
sP+Xyprd+gv2CtC62Cx3IpNHnzABQwPeYDW6ojRM5ilGRJWvHmoy394Mv5rBnDdW
70ybAB62rqv9WG+ybRWQHe+ULghrRSHdmzRmky3CmxdcP5iA5ekygvTHHIm8oTwH
xauKXbit3w+BEFE7VfAueGgVjTa3+HEfyJDhttha3LltZRGwzJgeaLVicSzLAoyH
734I60T3a9Ap00LCMPuS5hCBZFxlL0fanUWaHdEbCwgPPkua8H/aiav/8h1P92KD
mvH4sep46Chdo8AZs4HkXk+PbSP8ExFllJ2B9q9/P1UTAgMBAAE=
-----END PUBLIC KEY-----
"""
const MAX_LIFETIME := 7 * 86400


static func verify(record: Variant, now: int) -> String:
	if not record is Dictionary or record.get("version") != 1:
		return ""
	var url: Variant = record.get("url")
	var expires: Variant = record.get("expires")
	var signature: Variant = record.get("signature")
	if not url is String or not signature is String or typeof(expires) not in [TYPE_INT, TYPE_FLOAT]:
		return ""
	if expires <= now or expires > now + MAX_LIFETIME + 300 or int(expires) != expires:
		return ""
	var allowed := RegEx.new()
	allowed.compile(r"\Ahttps://[a-z0-9][a-z0-9-]{0,61}[a-z0-9]\.trycloudflare\.com\z")
	if not allowed.search(url) or signature.length() != 512:
		return ""
	var key := CryptoKey.new()
	if key.load_from_string(PUBLIC_KEY, true) != OK:
		return ""
	var message := "legenz-v1\n%s\n%d" % [url, int(expires)]
	var digest := message.sha256_buffer()
	var signed_bytes := Marshalls.base64_to_raw(signature)
	if Crypto.new().verify(HashingContext.HASH_SHA256, digest, signed_bytes, key):
		return url
	return ""
