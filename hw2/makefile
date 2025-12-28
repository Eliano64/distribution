BASE := 2252964-hw2

# 定义所有目标
Q1_TARGETS := $(BASE)-1-2 $(BASE)-1-3 $(BASE)-1-4 $(BASE)-1-5 $(BASE)-1-6
Q2_TARGETS := $(BASE)-q2-server $(BASE)-q2-client
ALL_TARGETS := $(Q1_TARGETS) $(Q2_TARGETS)

# 设置vpath搜索路径
vpath $(BASE)-1-2.go $(BASE)-q1-src/1.2
vpath $(BASE)-1-3.go $(BASE)-q1-src/1.3
vpath $(BASE)-1-4.go $(BASE)-q1-src/1.4
vpath $(BASE)-1-5.go $(BASE)-q1-src/1.5
vpath $(BASE)-1-6.go $(BASE)-q1-src/1.6
vpath $(BASE)-q2-client.go $(BASE)-q2-src/client 
vpath $(BASE)-q2-server.go $(BASE)-q2-src/server


all: init run-1 run-2

init : $(ALL_TARGETS)
	python 2252964-hw2-q1-src/2252964-hw2-1-1.py

# Q1系列的模式规则
$(BASE)-1-% : $(BASE)-1-%.go
	go build -o 2252964-hw2-q1-run/$@ $<

# Q2系列的模式规则
$(BASE)-q2-server : $(BASE)-q2-server.go
	go build -o 2252964-hw2-q2-run/$@ $<
$(BASE)-q2-client : $(BASE)-q2-client.go
	go build -o 2252964-hw2-q2-run/$@ $<

run-1 : 
	cd 2252964-hw2-q1-run/ && \
	for t in $(Q1_TARGETS); do \
		./$$t; \
	done
run-2 : 
	cd ./2252964-hw2-q2-run/ && \
	nohup ./2252964-hw2-q2-server > /dev/null 2>&1 & 
	sleep 2

	cd ./2252964-hw2-q2-run/ && \
	./2252964-hw2-q2-client
	-killall 2252964-hw2-q2-server

.PHONY: all init run-1 run-2


