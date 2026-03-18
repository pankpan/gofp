# gofp

My legacy project hex file patcher rewrite in Golang by AI.  

# File Patcher 2.0 (Go Port)

## Usage
```plaintext
fp {filename} {find hex} {edit hex} {skip N} {max modify N}
```

## Arguments
- `{filename}`: Target file path
- `{find hex}`: Hex pattern to find (e.g., `FFFFFFFF`)
- `{edit hex}`: Hex pattern to replace with (must be same length)
- `{skip N}`: *(Optional)* Skip first N matches (default 0)
- `{max modify N}`: *(Optional)* Max patches to apply (default 0 = all)

## Examples
```plaintext
fp game.bin FFFFFFFF 00000000
fp game.bin FFFFFFFF 00000000 2
fp game.bin FFFFFFFF 00000000 3 1
```
