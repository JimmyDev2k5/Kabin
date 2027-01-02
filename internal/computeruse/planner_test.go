package computeruse

import "testing"

func TestSupportedCodexDigest(t *testing.T) {
	for version, digest := range map[string]string{
		"0.180.0-alpha.5.1": "f1216cc853fff4bb8a82febef6aa2b6f5569741df1d35fd69c778127b9e1e268",
		"0.178.0-alpha.5":   "3b5d27fa797887349bf144e55dfcd1529edb0aee72f073d0f0ec1afacc7a8b56",
		"0.179.0-alpha.5.1": "226621cc5defa64283db7e38f9dca4ce3a83fc0502101b30a6f17a95eef19991",
	} {
		if !supportedCodexDigest(digest) {
			t.Errorf("verified CLI %s rejected", version)
		}
		for _, invalid := range []string{version, digest[:63], digest + "0", digest[:63] + "0"} {
			if supportedCodexDigest(invalid) {
				t.Errorf("accepted unverified digest %q", invalid)
			}
		}
	}
}
