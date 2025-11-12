package auth

import (
	"crypto/ed25519"
	"errors"
	"fmt"

	"github.com/gagliardetto/solana-go"
)

const (
	SignatureMessage = "Sign this message to authenticate with your Solana wallet: %s"
)

type SignatureVerifier struct{}

func NewSignatureVerifier() *SignatureVerifier {
	return &SignatureVerifier{}
}

func (v *SignatureVerifier) VerifySignature(walletAddress, signature, message string) error {
	pubKey, err := solana.PublicKeyFromBase58(walletAddress)
	if err != nil {
		return fmt.Errorf("invalid wallet address: %w", err)
	}

	sig, err := solana.SignatureFromBase58(signature)
	if err != nil {
		return fmt.Errorf("invalid signature format: %w", err)
	}

	messageBytes := []byte(message)

	if !ed25519.Verify(pubKey[:], messageBytes, sig[:]) {
		return errors.New("signature verification failed")
	}

	return nil
}

func GenerateAuthMessage(nonce string) string {
	return fmt.Sprintf(SignatureMessage, nonce)
}
