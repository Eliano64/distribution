BASE := 2252964-hw3
SHELL := /bin/bash

N ?= 3
MODE ?= gossip
TCP_BASE ?= 7000
UDP_BASE ?= 8000
ID ?= 0
QID ?=

SRC_DIR := 2252964-hw3-src
RUN_DIR := 2252964-hw3-run

NODE_BIN := $(RUN_DIR)/$(BASE)-node
CLIENT_BIN := $(RUN_DIR)/$(BASE)-client

all: demo

.NOTPARALLEL: demo demo-gossip demo-leader

demo:
	@set -euo pipefail; \
	qid="$(QID)"; \
	if [ -z "$$qid" ]; then \
		read -p "[query] 请输入要查询的学号（int）： " qid; \
	fi; \
	$(MAKE) demo-gossip N=$(N) QID=$$qid; \
	$(MAKE) demo-leader N=$(N) QID=$$qid

demo-gossip:
	@set -euo pipefail; \
	echo "========== DEMO (gossip) =========="; \
	$(MAKE) stop N=$(N) MODE=gossip >/dev/null 2>&1 || true; \
	$(MAKE) clean >/dev/null 2>&1 || true; \
	$(MAKE) start N=$(N) MODE=gossip; \
	sleep 1; \
	echo "[insert] 分块插入 2252964-hw2.dat1 (1024KB/block, 双副本)"; \
	printf "1\n0\n" | $(MAKE) client N=$(N) MODE=gossip; \
	qid="$(QID)"; \
	if [ -z "$$qid" ]; then \
		read -p "[query] 请输入要查询的学号（int）： " qid; \
	fi; \
	echo "[query] 成绩查询：学号=$$qid"; \
	printf "2\n$$qid\n0\n" | $(MAKE) client N=$(N) MODE=gossip; \
	echo "[membership] 初始成员列表"; \
	printf "3\n0\n" | $(MAKE) client N=$(N) MODE=gossip; \
	echo "[join] 新节点加入：node=$(N)"; \
	$(MAKE) add N=$(N) MODE=gossip ID=$(N); \
	sleep 2; \
	echo "[membership] 加入后成员列表"; \
	printf "3\n0\n" | $(MAKE) client N=$(N) MODE=gossip; \
	echo "[leave] 节点自愿离开：node=1"; \
	printf "4\n1\n0\n" | $(MAKE) client N=$(N) MODE=gossip; \
	sleep 2; \
	echo "[membership] 离开后成员列表"; \
	printf "3\n0\n" | $(MAKE) client N=$(N) MODE=gossip; \
	echo "[crash] 节点宕机：node=$(N)"; \
	$(MAKE) crash N=$(N) MODE=gossip ID=$(N); \
	sleep 3; \
	echo "[membership] 宕机检测后成员列表"; \
	printf "3\n0\n" | $(MAKE) client N=$(N) MODE=gossip; \
	$(MAKE) stop N=$(N) MODE=gossip >/dev/null 2>&1 || true; \
	echo "========== END (gossip) =========="

demo-leader:
	@set -euo pipefail; \
	echo "========== DEMO (leader) =========="; \
	$(MAKE) stop N=$(N) MODE=leader >/dev/null 2>&1 || true; \
	$(MAKE) clean >/dev/null 2>&1 || true; \
	$(MAKE) start N=$(N) MODE=leader; \
	sleep 1; \
	echo "[insert] 分块插入 2252964-hw2.dat1 (1024KB/block, 双副本)"; \
	printf "1\n0\n" | $(MAKE) client N=$(N) MODE=leader; \
	qid="$(QID)"; \
	if [ -z "$$qid" ]; then \
		read -p "[query] 请输入要查询的学号（int）： " qid; \
	fi; \
	echo "[query] 成绩查询：学号=$$qid"; \
	printf "2\n$$qid\n0\n" | $(MAKE) client N=$(N) MODE=leader; \
	echo "[membership] 初始成员列表"; \
	printf "3\n0\n" | $(MAKE) client N=$(N) MODE=leader; \
	echo "[join] 新节点加入：node=$(N)"; \
	$(MAKE) add N=$(N) MODE=leader ID=$(N); \
	sleep 2; \
	echo "[membership] 加入后成员列表"; \
	printf "3\n0\n" | $(MAKE) client N=$(N) MODE=leader; \
	echo "[leave] 节点自愿离开：node=1"; \
	printf "4\n1\n0\n" | $(MAKE) client N=$(N) MODE=leader; \
	sleep 2; \
	echo "[membership] 离开后成员列表"; \
	printf "3\n0\n" | $(MAKE) client N=$(N) MODE=leader; \
	echo "[crash] 节点宕机：node=$(N)"; \
	$(MAKE) crash N=$(N) MODE=leader ID=$(N); \
	sleep 3; \
	echo "[membership] 宕机检测后成员列表"; \
	printf "3\n0\n" | $(MAKE) client N=$(N) MODE=leader; \
	$(MAKE) stop N=$(N) MODE=leader >/dev/null 2>&1 || true; \
	echo "========== END (leader) =========="

build:
	@mkdir -p $(RUN_DIR)
	cd . && go build -o $(NODE_BIN) ./$(SRC_DIR)/cmd/node
	cd . && go build -o $(CLIENT_BIN) ./$(SRC_DIR)/cmd/client

run: build
	@set -euo pipefail; \
	mkdir -p $(RUN_DIR); \
	pids=""; \
	cleanup() { \
		for p in $$pids; do kill -TERM $$p 2>/dev/null || true; done; \
		sleep 1; \
		for p in $$pids; do kill -9 $$p 2>/dev/null || true; done; \
	}; \
	trap cleanup EXIT INT TERM; \
	for i in $$(seq 0 $$(( $(N) - 1 ))); do \
		tcp="127.0.0.1:$$(($(TCP_BASE)+$$i))"; \
		udp="127.0.0.1:$$(($(UDP_BASE)+$$i))"; \
		intro="127.0.0.1:$$(($(UDP_BASE)+0))"; \
		leader="127.0.0.1:$$(($(UDP_BASE)+0))"; \
		nohup ./$(NODE_BIN) -id $$i -n $(N) -tcp $$tcp -udp $$udp -mode $(MODE) -introducer $$intro -leader $$leader -data_dir $(RUN_DIR) > $(RUN_DIR)/node-$$i.log 2>&1 & \
		pids="$$pids $$!"; \
	done; \
	sleep 0.8; \
	cd $(RUN_DIR) && ../$(CLIENT_BIN) -n $(N) -tcp_base $(TCP_BASE) -file ../2252964-hw2.dat1

start: build
	@set -euo pipefail; \
	mkdir -p $(RUN_DIR); \
	for i in $$(seq 0 $$(( $(N) - 1 ))); do \
		tcp="127.0.0.1:$$(($(TCP_BASE)+$$i))"; \
		udp="127.0.0.1:$$(($(UDP_BASE)+$$i))"; \
		intro="127.0.0.1:$$(($(UDP_BASE)+0))"; \
		leader="127.0.0.1:$$(($(UDP_BASE)+0))"; \
		echo "[start] node=$$i tcp=$$tcp udp=$$udp mode=$(MODE)"; \
		nohup ./$(NODE_BIN) -id $$i -n $(N) -tcp $$tcp -udp $$udp -mode $(MODE) -introducer $$intro -leader $$leader -data_dir $(RUN_DIR) > $(RUN_DIR)/node-$$i.log 2>&1 & \
		echo $$! > $(RUN_DIR)/node-$$i.pid; \
		echo "[start] node=$$i pid=$$(cat $(RUN_DIR)/node-$$i.pid)"; \
	done

client: build
	cd $(RUN_DIR) && ../$(CLIENT_BIN) -n $(N) -tcp_base $(TCP_BASE) -file ../2252964-hw2.dat1

add: build
	@set -euo pipefail; \
	mkdir -p $(RUN_DIR); \
	tcp="127.0.0.1:$$(($(TCP_BASE)+$(ID)))"; \
	udp="127.0.0.1:$$(($(UDP_BASE)+$(ID)))"; \
	intro="127.0.0.1:$$(($(UDP_BASE)+0))"; \
	leader="127.0.0.1:$$(($(UDP_BASE)+0))"; \
	echo "[add] node=$(ID) tcp=$$tcp udp=$$udp mode=$(MODE)"; \
	nohup ./$(NODE_BIN) -id $(ID) -n $$(( $(N) + 1 )) -tcp $$tcp -udp $$udp -mode $(MODE) -introducer $$intro -leader $$leader -data_dir $(RUN_DIR) > $(RUN_DIR)/node-$(ID).log 2>&1 & \
	echo $$! > $(RUN_DIR)/node-$(ID).pid
	@echo "[add] node=$(ID) pid=$$(cat $(RUN_DIR)/node-$(ID).pid)"

leave:
	@set -euo pipefail; \
	if [ -f "$(RUN_DIR)/node-$(ID).pid" ]; then \
		echo "[leave] sending TERM to node=$(ID) pid=$$(cat "$(RUN_DIR)/node-$(ID).pid")"; \
		kill -TERM $$(cat "$(RUN_DIR)/node-$(ID).pid") 2>/dev/null || true; \
	else \
		echo "[leave] node=$(ID) pid file not found"; \
	fi

crash:
	@set -euo pipefail; \
	if [ -f "$(RUN_DIR)/node-$(ID).pid" ]; then \
		echo "[crash] sending KILL to node=$(ID) pid=$$(cat "$(RUN_DIR)/node-$(ID).pid")"; \
		kill -9 $$(cat "$(RUN_DIR)/node-$(ID).pid") 2>/dev/null || true; \
	else \
		echo "[crash] node=$(ID) pid file not found"; \
	fi

stop:
	@set -euo pipefail; \
	if ls $(RUN_DIR)/node-*.pid >/dev/null 2>&1; then \
		echo "[stop] stopping nodes..."; \
		for f in $(RUN_DIR)/node-*.pid; do kill -TERM $$(cat $$f) 2>/dev/null || true; done; \
		sleep 1; \
		for f in $(RUN_DIR)/node-*.pid; do kill -9 $$(cat $$f) 2>/dev/null || true; done; \
		rm -f $(RUN_DIR)/node-*.pid; \
		echo "[stop] done"; \
	fi

clean:
	rm -rf $(RUN_DIR)

.PHONY: all build run start client add leave crash stop clean
