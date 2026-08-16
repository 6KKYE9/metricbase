# metricbase

你手头一堆散点的指标（CPU、QPS、温度），想查「过去一小时平均多少」还得现写 SQL 或翻文件。metricbase 是个轻量时序库 + HTTP 接口：写点、查区间、聚合 sum/avg/max/min，几行就搞定，不依赖任何外部存储。

## 起服务

```bash
metricbase -addr :8080
```

## 写一个点

```bash
curl -X POST localhost:8080/write \
  -d '{"name":"cpu","value":0.73,"ts":0}'
```

`ts` 是 unix 秒，填 0 表示用服务器当前时间。

## 查聚合

```bash
# 过去一小时的 cpu 平均值
curl "localhost:8080/query?name=cpu&agg=avg&start=-1h"
```

`start` / `end` 支持三种写法：

- 相对：`"-1h"`、`"-30m"`、`"-7d"`（基于当前时间往前推）
- 绝对：`1700000000`（unix 秒）
- `"now"`

`agg` 取值：`sum` / `avg` / `max` / `min` / `count`。没有数据的区间返回 `found:false` 而不是报错。

## 看原始点和指标列表

```bash
curl "localhost:8080/points?name=cpu&start=-1h"
curl "localhost:8080/series"
```

## 几个设计点

- 数据全在内存，按指标名分桶，每条序列可设容量上限（`-cap`），超出丢最老的——适合做本地监控探针，不适合当长期数据库。
- 区间是闭区间 `[start, end]`，边界点也算。
- 并发读写带锁，写接口和生产可以同一进程跑。

## License

MIT
