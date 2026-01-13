LB_URL := http://localhost:8088
WORK_MS := 5000
PARALLEL := 10
REQUESTS := 20

.PHONY: help
help:
	@echo ""
	@echo "Targets disponíveis:"
	@echo "  make ping        -> request simples (1x)"
	@echo "  make ping-loop   -> várias requests sequenciais"
	@echo "  make work        -> request longa (1x)"
	@echo "  make work-par    -> várias requests longas em paralelo"
	@echo "  make burst       -> burst concorrente (simula carga)"
	@echo ""

.PHONY: ping
ping:
	curl -s $(LB_URL) && echo ""

.PHONY: ping-loop
ping-loop:
	@for i in `seq 1 10`; do \
		echo "Request $$i:"; \
		curl -s $(LB_URL); \
		echo ""; \
	done

.PHONY: work
work:
	curl -s "$(LB_URL)/work?ms=$(WORK_MS)" && echo ""

.PHONY: work-par
work-par:
	@echo "Executing $(PARALLEL) long requests ($(WORK_MS)ms) in pararel"
	@for i in `seq 1 $(PARALLEL)`; do \
		curl -s "$(LB_URL)/work?ms=$(WORK_MS)" & \
	done; \
	wait; \
	echo ""


.PHONY: burst
burst:
	@echo "Burst: $(REQUESTS) requests with $(PARALLEL) concorrent"
	@for i in `seq 1 $(REQUESTS)`; do \
		curl -s "$(LB_URL)/work?ms=$(WORK_MS)" & \
		if [ $$((i % $(PARALLEL))) -eq 0 ]; then wait; fi; \
	done; \
	wait; \
	echo ""

