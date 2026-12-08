package email

import "testing"

func TestAccountDtoNeverExposesTheStoredLastErrorText(t *testing.T) {
	cases := []struct {
		status          AccountStatus
		storedLastError string
		expectedMessage string
	}{
		{StatusLinked, "", ""},
		{StatusReauthRequired, LastErrorReauthRequired, "EMAIL_OAUTH_REAUTH_REQUIRED"},
		{StatusReauthRequired, "email: google refresh failed: invalid_grant", "EMAIL_OAUTH_REAUTH_REQUIRED"},
		{StatusError, `email: oauth request failed: Post "https://x"`, "EMAIL_ACCOUNT_LAST_SYNC_FAILED"},
	}
	for _, testCase := range cases {
		accountDto := AccountModel{Status: testCase.status, LastError: testCase.storedLastError}.toDto()
		if accountDto.LastError != testCase.expectedMessage {
			t.Fatalf("%s %q: expected %q, got %q", testCase.status, testCase.storedLastError, testCase.expectedMessage, accountDto.LastError)
		}
	}
}
