#!/usr/bin/env python3
import sys, json

# список имён для регистров (по даташиту URUS PM)
NAMES = [
    "bin0","bin1","bin2","bin3","bin4","bin5","bin6","bin7",
    "bin8","bin9","bin10","bin11","bin12","bin13","bin14","bin15",
    "bin16","bin17","bin18","bin19","bin20","bin21","bin22","bin23",
    "bin_1m_tof","bin_3m_tof","bin_5m_tof","bin_7m_tof",
    "sampling_period","sample_flow_rate","temperature","humidity",
    "laser_status","raw_pm_25","raw_pm_10","pma","pmb","pmc",
    "reject_count_ratio","reject_count_glitch","reject_count_long_tof",
    "reject_count_out_of_range","fan_rev_count",
    # запас на будущее (если COUNT=51, а имен меньше)
    "reserved1","reserved2","reserved3","reserved4",
    "reserved5","reserved6","reserved7","reserved8","reserved9"
]

for line in sys.stdin:
    try:
        obj = json.loads(line)
        regs = obj["registers"]

        parsed = {"timestamp": obj["timestamp"]}
        for i, name in enumerate(NAMES):
            if i < len(regs):
                parsed[name] = regs[i]

        print(json.dumps(parsed))
    except Exception as e:
        print(f"parse error: {e}", file=sys.stderr)
