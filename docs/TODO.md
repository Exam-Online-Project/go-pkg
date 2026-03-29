# TODO — go-pkg

> Shared Go module for ExamOnline microservices.
> Module: `github.com/Exam-Online-Project/go-pkg`

---

## ✅ Phase 1 — Initial Release (v0.1.0)

- [x] Khởi tạo Go module: `github.com/Exam-Online-Project/go-pkg`
- [x] Implement packages: `logger`, `database`, `config`, `messaging`, `outbox`, `inbox`, `schema/*`
- [x] Viết unit tests (28 tests, all pass with `-race`)
- [x] Setup GitHub Actions CI (`release.yml`) — test + auto-release on tag push
- [x] Setup GitHub repo: `Exam-Online-Project/go-pkg`
- [x] Tag `v0.1.0` và push → CI tạo GitHub Release ✅

---

## ⏳ Phase 2 — Integration & Stabilization

- [x] Xóa `replace` directive trong go.mod của tất cả 5 services (sau khi publish go-pkg)
- [x] Verify: tất cả 5 services build thành công với `go get github.com/Exam-Online-Project/go-pkg@v0.1.0`
- [ ] Khởi động 2+ services cùng lúc — verify events flow qua Kafka
- [ ] Verify: inbox/outbox cycle hoàn tất cross-service

---

## 🟢 Phase 3 — Future Improvements

- [x] Thêm `DeletePublished` cleanup utility — `outbox.Repository.DeletePublished()` đã có trong interface
- [x] Thêm exponential backoff vào shared `outbox/relay.go` — `backoffStep` + `backoffDuration()` capped 60s
- [x] Thêm `MarkDispatched` flow vào shared `inbox/processor.go` — flow: received → dispatched → completed/failed
- [x] CI: thêm coverage reporting — `coverprofile` + upload artifact
- [x] CI: thêm golangci-lint — `golangci/golangci-lint-action@v6`
- [x] Documentation: godoc comments cho exported types — tất cả exported types/funcs đã có comments

---

_Cập nhật lần cuối: 2026-03-29 (Phase 2 partially completed, Phase 3 completed)_
