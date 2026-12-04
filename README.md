<img width="1124" height="1216" alt="image" src="https://github.com/user-attachments/assets/eacd18fa-c445-40c6-a7bf-2488cbc2842e" />

의료 PHI 마스킹 및 Linux 컨테이너 런타임
2026 Capstone Project · Go · Python · C++ · ONNX Runtime · Linux

의료 텍스트의 개인정보(PHI)를 탐지·마스킹하고, 직접 구현한 Linux 컨테이너 환경에서 AI 모델을 실행하는 졸업작품입니다.
주요 기능
- PHI 탐지·마스킹: Go 정규식·문맥 규칙과 DistilBERT AI 탐지 결과를 결합해 이름, 연락처, 날짜 등의 개인정보를 [NAME], [PHONE] 등으로 마스킹
- 경량 컨테이너 런타임: Linux Namespace, Cgroup v2, BusyBox RootFS를 이용한 실행 환경 격리
- 모델 보호: 읽기 전용 모델 마운트 및 SHA-256 무결성 검사
- AI 추론: 자체 컨테이너 내부에서 C++ ONNX Runtime 기반 DistilBERT 모델 실행
- 테스트: PHI 탐지 성능 평가 및 컨테이너 격리·자원 제한 검증
주요 파일
경로	설명
main.go	컨테이너 런타임
phi/	PHI 탐지·마스킹 코드
ai/	DistilBERT 탐지 및 ONNX 추론 코드
cmd/phi-ai-demo/	실시간 텍스트 마스킹 프로그램
cmd/phi-eval/	PHI 탐지 정확도 평가
demo.sh	컨테이너 보안 기능 시연
config*.json	컨테이너 실행 설정


실행 및 시연
Ubuntu에서 Go, Python 가상환경, DistilBERT 모델, ONNX Runtime, BusyBox RootFS 등을 준비한 뒤 프로젝트 루트에서 실행합니다.
# Go 빌드 및 테스트
go test ./...
go build -o bin/capstone-runtime .
go build -o bin/phi-ai-demo ./cmd/phi-ai-demo
go build -o bin/phi-eval ./cmd/phi-eval

# 1. 실시간 PHI 마스킹
./bin/phi-ai-demo

# 2. 컨테이너 보안 시연
./demo.sh

# 3. 컨테이너 내부 AI 추론
sudo env MINI_CONTAINER_CONFIG="$PWD/config.phi.json" ./bin/capstone-runtime

# 4. 탐지 정확도 평가
./bin/phi-eval
가상 의료 문장 시연 예시:
Patient John Smith visited Boston General Hospital on March 12, 2024. His phone number is 555-123-4567.
→ Patient [NAME] visited [LOCATION] General Hospital on [DATE]. His phone number is [PHONE].
PHI 탐지 평가 결과
가상 의료 문장 10개로 구성한 소규모 테스트 결과입니다.
지표	Go 단독	AI + Go
Precision	100%	100%
Recall	90%	90%
F1 Score	94.74%	94.74%
