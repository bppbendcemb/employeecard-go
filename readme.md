set GOOS=windows
set GOARCH=386
set CGO_ENABLED=1
go build -ldflags "-s -w -H=windowsgui" -o NFCCard.exe main.go

$env:CGO_ENABLED = "1"
$env:GOOS = "windows"
$env:GOARCH = "386"
$env:CC = "C:\mingw32\bin\gcc.exe"

cd e:\workspace\employeecard-go
echo "# employeecard-go" >> README.md
git init
git add README.md
git commit -m "first commit"
git branch -M main
git remote add origin git@github.com:bppbendcemb/employeecard-go.git
git push -u origin main
