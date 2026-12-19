# friction

Find the biggest files under a directory.

    > friction -n 3 C:\Users\You\Downloads

    SIZE       PATH
    2.8 MB     ...\ubuntu.iso
    857.4 KB   ...\notes.zip
    1.2 KB     ...\readme.txt

## Flags
- `-n N` — how many files to show (default 10)

## What it doesn't do
Single-threaded. Skips folders it can't read and says so.