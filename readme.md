set GOOS=windows
set GOARCH=386
set CGO_ENABLED=1
go build -ldflags "-s -w -H=windowsgui" -o Write_Card_win7.exe main.go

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
git remote add origin https://github.com/bppbendcemb/employeecard-go.git
git push -u origin main

git rm --cached go1.20.14.windows-amd64.msi

git rm --cached winlibs-i686-posix-dwarf-gcc-14.3.0-mingw-w64msvcrt-12.0.0-r1.7z

git rm --cached acsunidrv-windows-installer-4.4.2.1-20251211.zip

git rm --cached NFCCard.exe

<!-- แปลง UID เป็น Serial -->

UID เป็นเลขฐาน 16 วิธีแปลงให้สลับหน้าไปหลังแล้วแปลงเป็นเลขฐาน10