DIR="${1:-.}"
TOP_N=5

echo "Les $TOP_N plus gros fichiers dans $DIR:"
echo "------------------------------------------------------------"


find "$DIR" -type f -exec du -h {} + 2>/dev/null | sort -rh | head -n "$TOP_N" | cat -n

