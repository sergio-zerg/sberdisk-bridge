package menu

import (
	"testing"

	"github.com/sergio-zerg/sberdisk-bridge/desktop/internal/status"
	"github.com/sergio-zerg/sberdisk-bridge/pkg/sberdisk"
)

var signedIn = status.State{Kind: status.SignedIn, Quota: sberdisk.Quota{Total: 2290291310592, Used: 1342969601}}

// TestBuild covers every state the owner can meet: what is visible, what it
// says, and the icon.
func TestBuild(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   Input
		want View
	}{
		{
			name: "signed out: only sign in",
			in:   Input{State: status.State{Kind: status.SignedOut}},
			want: View{
				Status: "Вы не вошли в СберДиск", InfoHidden: true, OpenLabel: Open, OpenHidden: true,
				OpenEnabled: true, EjectHidden: true, SignOutHide: true,
			},
		},
		{
			name: "signed in, disk not open: open, grey icon",
			in:   Input{State: signedIn},
			want: View{
				Status: "СберДиск: занято 1,3 ГБ из 2 133 ГБ", InfoHidden: true, SignInHidden: true,
				OpenLabel: Open, OpenEnabled: true, EjectHidden: true,
			},
		},
		{
			name: "opening: label says so, item disabled",
			in:   Input{State: signedIn, Mounting: true},
			want: View{
				Status: "СберДиск: занято 1,3 ГБ из 2 133 ГБ", InfoHidden: true, SignInHidden: true,
				OpenLabel: Opening, EjectHidden: true,
			},
		},
		{
			name: "open, all uploaded: bright icon, eject shown",
			in:   Input{State: signedIn, Mounted: true},
			want: View{
				Status: "СберДиск: занято 1,3 ГБ из 2 133 ГБ", Info: "Все файлы на СберДиске ✓",
				SignInHidden: true, OpenLabel: Open, OpenEnabled: true, Mounted: true,
			},
		},
		{
			name: "ejecting, nothing to upload: open and eject disabled",
			in:   Input{State: signedIn, Mounted: true, Ejecting: true},
			want: View{
				Status: signedIn.Line(), InfoHidden: true,
				SignInHidden: true, OpenLabel: Open, Ejecting: true, Mounted: true,
			},
		},
		{
			name: "ejecting, waiting for uploads",
			in:   Input{State: signedIn, Mounted: true, Ejecting: true, Pending: 1},
			want: View{
				Status: signedIn.Line(), Info: "Отключу, когда загружу: 1 файл…",
				SignInHidden: true, OpenLabel: Open, Ejecting: true, Mounted: true,
			},
		},
		{
			name: "open, uploading",
			in:   Input{State: signedIn, Mounted: true, Pending: 3},
			want: View{
				Status: "СберДиск: занято 1,3 ГБ из 2 133 ГБ", Info: "Загружаю на СберДиск: 3 файла…",
				SignInHidden: true, OpenLabel: Open, OpenEnabled: true, Mounted: true,
			},
		},
		{
			name: "open, an upload failed",
			in:   Input{State: signedIn, Mounted: true, Pending: 1, Failed: 1},
			want: View{
				Status: "СберДиск: занято 1,3 ГБ из 2 133 ГБ", Info: "Не загрузилось: 1 файл — подробности в журнале",
				SignInHidden: true, OpenLabel: Open, OpenEnabled: true, Mounted: true,
			},
		},
		{
			name: "error wins over uploads",
			in:   Input{State: signedIn, Err: "нет сессии — войдите"},
			want: View{
				Status: "СберДиск: занято 1,3 ГБ из 2 133 ГБ", Info: "нет сессии — войдите",
				SignInHidden: true, OpenLabel: Open, OpenEnabled: true, EjectHidden: true,
			},
		},
		{
			name: "session expired while open: sign in again, still can eject",
			in:   Input{State: status.State{Kind: status.Expired}, Mounted: true},
			want: View{
				Status: "Вход в СберДиск истёк — войдите снова", Info: "Все файлы на СберДиске ✓",
				OpenLabel: Open, OpenEnabled: true, Mounted: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Build(tt.in); got != tt.want {
				t.Errorf("Build =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}

func TestFiles(t *testing.T) {
	t.Parallel()

	for n, want := range map[int]string{1: "1 файл", 2: "2 файла", 5: "5 файлов", 11: "11 файлов", 21: "21 файл", 104: "104 файла"} {
		if got := files(n); got != want {
			t.Errorf("files(%d) = %q, want %q", n, got, want)
		}
	}
}
