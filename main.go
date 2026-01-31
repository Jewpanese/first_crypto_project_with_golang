package main

func createHash (key string) string {
  hasher := md5.New()
  hasher.Write([]byte(key))
  return hex.EncodeToString(hasher.Sum(nil))
}

func encrypt (data []byte, passphrase string) []byte {
  block, _ := aes.NewCipher([]byte(createHash(passphrase)))
  gcm, _ :=cipher.NewGCM(block)
  nonce := make([]byte, gcm.NonceSize())
  io.ReadFull(rand.Reader, Nonce)
  ciphertext := gcm.Seal(nonce, nonce, data, nil)
  return ciphertext
}

func main() {
  ciphertext := encrypt([]byte("Hello World"), "password")
  fmt.Println(ciphertext) 
}
