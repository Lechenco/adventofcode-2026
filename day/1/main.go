package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func main() {
	inputPath := "./input.txt"
	nValues := 3

	start := time.Now()
	data := ReadFile(inputPath)

	count := CountData(data)

	kvlist := MakeKVList(count)


	MultiplyKeys := func(acc int, kv KeyValue) int {
		key, _ := strconv.ParseInt(kv.Key, 10, 64)
		return acc * int(key)
	}

	sortedList := kvlist.Sort(func(a, b KeyValue) int { return b.Value - a.Value})

	decList := sortedList[:nValues]
	result1 := decList.Reduce(1, MultiplyKeys)

	cresList := sortedList[len(sortedList)-nValues:]
	result2 := cresList.Reduce(1, MultiplyKeys)
	elapsed := time.Since(start)

	fmt.Println("Result 1 - ", decList, result1)
	fmt.Println("Result 2 - ", cresList, result2)
	fmt.Println("Execution time:", elapsed)
}

func MakeKVList(count map[string]int) KVList {
	kvlist := make(KVList, len(count))
	i := 0
	for k := range count {
		kvlist[i] = KeyValue{
			k, count[k],
		}
		i++
	}
	return kvlist
}

func CountData(data string) map[string]int {
	count := make(map[string]int)
	for v := range strings.SplitSeq(data, "\n") {
		if v == "" {
			continue
		}
		count[v]++
	}
	return count
}

func ReadFile(inputPath string) string {
	f, err := os.ReadFile(inputPath)
	if err != nil {
		panic("Não foi possivel abrir o arquivo")
	}
	data := string(f)

	return data
}

type KeyValue struct {
	Key string
	Value int
}

type KVList []KeyValue

func (list KVList) Reduce(init int, f func(acc int, kv KeyValue) int) int {
	acc := init
	for _, v := range list {
		acc = f(acc, v)
	}
	return acc
}

func (list KVList) Sort(f func (a, b KeyValue) int) KVList {
	cloned := slices.Clone(list)
	slices.SortFunc(cloned, f)

	return cloned
}

