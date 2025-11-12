package auth

type NetworkType string

const (
	NetworkMainnet NetworkType = "mainnet"
	NetworkDevnet  NetworkType = "devnet"
	NetworkTestnet NetworkType = "testnet"
)

type LoginWithSolanaWalletRequest struct {
	WalletAddress string      `json:"wallet_address" example:"7xKXtg2CW87d97TXJSDpbD5jBkheTqA83TZRuJosgAsU"`
	Network       NetworkType `json:"network" enums:"mainnet,devnet,testnet" example:"devnet"`
	Signature     string      `json:"signature" example:"base64_encoded_signature"`
	Nonce         string      `json:"nonce" example:"random_nonce_string"`
}

type LoginWithSolanaWalletResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	Network      NetworkType `json:"network" enums:"mainnet,devnet,testnet"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" example:"refresh_token_string"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" example:"refresh_token_string"`
}

type RefreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
