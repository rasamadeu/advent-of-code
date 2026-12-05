source ./.env

mkdir ./${1}/${2}
curl --cookie "session=$SESSION" https://adventofcode.com/$1/day/$2/input > ./${1}/${2}/input.dat
