package jobs

import "testing"

func TestCreateJobRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		wantErr bool
	}{
		{
			name:    "valid object",
			payload: `{"email":"user@example.com"}`,
			wantErr: false,
		},
		{
			name:    "valid nested object",
			payload: `{"report":{"id":42,"format":"pdf"}}`,
			wantErr: false,
		},
		{
			name:    "empty payload",
			payload: "",
			wantErr: true,
		},
		{
			name:    "invalid JSON",
			payload: `{"email":}`,
			wantErr: true,
		},
		{
			name:    "null payload",
			payload: `null`,
			wantErr: true,
		},
		{
			name:    "array payload",
			payload: `[]`,
			wantErr: true,
		},
		{
			name:    "string payload",
			payload: `"hello"`,
			wantErr: true,
		},
		{
			name:    "number payload",
			payload: `42`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := CreateJobRequest{
				Payload: []byte(tt.payload),
			}

			err := req.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v",
					err, tt.wantErr)
			}
		})
	}
}
