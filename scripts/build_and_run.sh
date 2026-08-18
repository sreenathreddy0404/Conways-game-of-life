INPUT_FILE_PATH=$1
NUMBER_OF_ITERATIONS=$2

go build -o gameoflife ../cmd/main
./gameoflife $INPUT_FILE_PATH $NUMBER_OF_ITERATIONS
