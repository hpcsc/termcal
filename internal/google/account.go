package google

// Account is the sign-in of one Google account.
type Account struct {
	Email        string `json:"email"`
	Client       Client `json:"client"`
	RefreshToken string `json:"refreshToken"`
}

// Client is the OAuth client of the user. Google does not treat its secret as confidential in a desktop app.
type Client struct {
	ID     string `json:"id"`
	Secret string `json:"secret"`
}
