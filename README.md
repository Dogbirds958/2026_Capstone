<img width="1124" height="1216" alt="image" src="https://github.com/user-attachments/assets/eacd18fa-c445-40c6-a7bf-2488cbc2842e" />

# 의료 PHI 마스킹 및 경량 Linux 컨테이너 런타임

**2026 Capstone Project** · Go / Python / C++ / ONNX Runtime / Linux

의료 텍스트에 포함된 개인식별정보(PHI, *Protected Health Information*)를 탐지·마스킹하고, AI 추론 프로그램을 격리된 Linux 컨테이너 환경에서 실행하기 위한 졸업작품 프로젝트입니다.

이 프로젝트는 두 가지 기능을 구현하고 검증합니다.

1. **PHI 탐지·마스킹:** Go 정규식·문맥 규칙과 DistilBERT 기반 토큰 분류 결과를 결합하여 개인정보를 탐지하고 마스킹
2. **자체 컨테이너 런타임:** Linux Namespace, Cgroup v2, BusyBox RootFS 및 읽기 전용 모델 마운트를 이용한 격리 환경에서 ONNX 추론 실행

> **구현 범위:** 현재 `phi-ai-demo`는 **호스트에서 Python AI 탐지와 Go 마스킹을 통합**하고, `capstone-runtime`은 **별도로 컨테이너 내부 ONNX 추론**을 실행합니다. 두 경로를 하나의 엔드투엔드 컨테이너 내 PHI 처리 파이프라인으로 완전히 통합한 상태는 아닙니다.

## 주요 기능

| 구분 | 기능 |
| --- | --- |
| 개인정보 탐지 | 한국어 이름·전화번호·주민등록번호·환자 ID·진료기록번호, 이메일, IPv4, 일부 영어 이름·날짜·전화번호 등 |
| AI 기반 탐지 | DistilBERT 토큰 분류 모델의 PHI 엔티티 예측 및 Go 엔티티 변환 |
| 개인정보 마스킹 | 탐지 범위를 `[NAME]`, `[PHONE]`, `[LOCATION]` 등의 유형별 표시로 치환 |
| 컨테이너 격리 | PID·Network Namespace, RootFS 격리 |
| 자원 제어 | Cgroup v2를 통한 CPU·메모리·프로세스 제한 설정 |
| 모델 보호 | 모델 디렉터리 읽기 전용 바인드 마운트, 모델 파일 무결성 검사 |
| 추론 | C++ ONNX Runtime 실행기에서 모델 추론 및 실행 시간 출력 |
| 검증 | Go 단위 테스트, 격리 시연 스크립트, PHI Precision·Recall·F1 평가 |

## 시스템 구성

```text
[호스트: AI + Go PHI 마스킹]
가상 의료 텍스트 ─┬─> Go 규칙·문맥 탐지 ─┐
                 └─> Python DistilBERT ─> 엔티티 변환 ─┤
                                                  ▼
                                             엔티티 병합
                                                  ▼
                                              PHI 마스킹

[별도 검증: 경량 컨테이너 내부 ONNX 추론]
Go 컨테이너 런타임
  ├─ Namespace (PID / Network)
  ├─ BusyBox RootFS + 파일시스템 격리
  ├─ Cgroup v2 (CPU / Memory / PIDs)
  ├─ 읽기 전용 모델 마운트
  └─ C++ ONNX Runtime → DistilBERT 토큰별 추론 결과
```

`demo.sh`는 Go PHI 마스킹 후 **마스킹된 텍스트의 컨테이너 전달**을 검증하며, Namespace·파일시스템·Cgroup 시연도 함께 실행합니다. 이 전달 데모와 위의 호스트 AI 통합 데모는 서로 다른 실행 경로입니다.

## 기술 스택

- **Go:** 컨테이너 런타임, PHI 정규식 탐지·마스킹, 통합 실행 및 평가 CLI
- **Python / PyTorch / Transformers:** DistilBERT 기반 PHI 탐지, 토큰화, ONNX 내보내기
- **C++ / ONNX Runtime:** 컨테이너 내 ONNX 추론 실행기
- **Linux:** Namespace, Cgroup v2, chroot/RootFS, bind mount
- **BusyBox:** 최소 컨테이너 사용자 공간

## 프로젝트 구조

```text
.
├── main.go                         # Go 컨테이너 런타임
├── go.mod
├── phi/                            # PHI 탐지·마스킹·병합 및 테스트
├── cmd/
│   ├── phi-ai-demo/                # 대화형 AI + Go PHI 마스킹
│   ├── phi-eval/                   # 규칙 기반 / 통합 탐지 성능 평가
│   ├── phitest/                    # Go PHI 테스트 CLI
│   └── demo/                       # 컨테이너 전달 데모 CLI
├── ai/
│   ├── phi_detector/              # Python 탐지·브리지·ONNX 준비 코드
│   ├── phi_inference_runner.cpp    # PHI ONNX C++ 추론기
│   ├── inference_runner.cpp        # 기본 분류 모델 추론기
│   └── CMakeLists.txt
├── tests/
│   ├── phi_ai/                     # 가상 PHI 평가 데이터·평가 코드
│   └── test_*.sh                   # 런타임·격리·리소스 테스트
├── scripts/
├── config.*.json                   # 기능별 실행 설정
├── demo.sh                         # 보안 시연 (마스킹 전달·격리·Cgroup)
├── setup_*.sh                      # 일부 개발 환경 구축 스크립트
└── .gitignore
```

`bin/`, `build/`, `.venv-phi-ai/`, `busybox-rootfs/`, `third_party/onnxruntime/`, `model-store/` 등의 실행 산출물·의존 라이브러리·모델 파일은 저장소에 포함되지 않을 수 있습니다.

## 실행 환경 및 사전 준비

- **개발·시연 환경:** Ubuntu 22.04 기반 Linux (VMware 가상 머신)
- Go, Python 3 및 `venv`, C/C++ 빌드 도구, CMake
- Linux **Cgroup v2** 및 컨테이너 실행에 필요한 권한 (`sudo`)
- ONNX Runtime C++ 라이브러리와 컨테이너 RootFS
- 별도로 준비한 DistilBERT PHI 모델 가중치·토크나이저 및 ONNX 모델

**중요:** 저장소에 PHI 모델 가중치가 포함되어 있지 않습니다. 모델을 제공처의 배포 조건에 따라 별도로 준비하고 `model-store/transformer-deid/distilbert/`에 배치해야 합니다. 본 프로젝트에서 사용한 모델은 *Transformer-DeID*의 DistilBERT 기반 PHI 토큰 분류 모델입니다. 모델 출처와 라이선스·접근 요건을 확인한 후 사용하세요.

`config.phi.json`의 모델 및 입력 마운트 `host_path`에는 기존 개발 머신의 **절대경로**가 들어 있으므로, 다른 컴퓨터에서 실행할 때 해당 경로를 수정해야 합니다. 또한 `--sequence-length` 값은 준비한 입력의 실제 토큰 수와 일치해야 합니다.

### 1) Go 소스 빌드 및 테스트

프로젝트 루트에서 실행합니다.

```bash
go test ./...

go build -o bin/capstone-runtime .
go build -o bin/phi-ai-demo ./cmd/phi-ai-demo
go build -o bin/phi-eval ./cmd/phi-eval
go build -o bin/capstone-demo ./cmd/demo
```

### 2) Python PHI 탐지 환경

`phi-ai-demo`는 프로젝트 루트의 `.venv-phi-ai/bin/python`을 직접 실행합니다. 가상환경과 AI 모델이 준비되어 있어야 합니다.

```bash
python3 -m venv .venv-phi-ai
source .venv-phi-ai/bin/activate
```

Python의 `torch`, `transformers`, `numpy`, `onnx`, `onnxruntime` 등 실제 사용한 버전을 설치해야 합니다. **현재 `ai/requirements.txt`에는 `torch`와 `transformers`가 포함되지 않으므로 그 파일만으로 PHI 탐지 환경이 완성되지는 않습니다.** 모델 변환 및 토크나이저에 필요한 패키지는 호환되는 버전으로 별도 설치·검증하세요.

### 3) ONNX Runtime C++ 및 RootFS

저장소에 포함된 구축 스크립트는 기본 분류 모델용 경로도 포함하므로, PHI 추론 환경을 구성할 때 추가 배치가 필요할 수 있습니다.

```bash
./setup_build_tools.sh
./setup_onnxruntime_cpp.sh

# CMake 사용 가능 환경에서
cmake -DONNXRUNTIME_ROOT="$PWD/third_party/onnxruntime" -S ai -B build/ai
cmake --build build/ai --parallel

# 기본 BusyBox RootFS 구성
sudo ./setup_busybox_rootfs.sh
```

> `setup_busybox_rootfs.sh`는 기본 `inference-runner`를 복사합니다. **PHI 추론에는** 추가로 `build/ai/phi-inference-runner`와 해당 실행 파일의 공유 라이브러리를 RootFS의 `/bin/phi-inference-runner`에서 실행할 수 있도록 준비해야 합니다. 현재 저장소에 별도의 일괄 PHI 환경 설치 스크립트가 완성되어 있지는 않습니다.

## 시연 방법

아래 명령어는 **모델·가상환경·실행 파일·RootFS·입력 파일을 구성한 Ubuntu 시연 환경** 기준입니다.

### 1. 대화형 PHI 마스킹

```bash
./bin/phi-ai-demo
```

입력 예시 (가상 데이터):

```text
Patient John Smith visited Boston General Hospital on March 12, 2024. His phone number is 555-123-4567.
```

기존 시연 환경에서 확인된 출력:

```text
Masked: Patient [NAME] visited [LOCATION] General Hospital on [DATE]. His phone number is [PHONE].
Type=NAME Source=context-regex-en
Type=LOCATION Source=ai-distilbert
Type=DATE Source=regex
Type=PHONE Source=regex
```

프로그램 종료: `exit`

### 2. 컨테이너 보안 기능 시연

```bash
./demo.sh
```

이 스크립트는 다음 사항을 차례로 검증합니다.

1. Go PHI 마스킹 및 마스킹된 데이터의 컨테이너 전달
2. PID·Network Namespace 분리
3. 호스트 테스트 파일 격리 및 모델 디렉터리 읽기 전용 보호
4. Cgroup CPU·메모리·프로세스 수 설정 확인

기존 시연에서는 각 격리 테스트가 통과했습니다. `demo.sh`는 내부적으로 `sudo`를 사용하며, 필요한 바이너리와 RootFS가 미리 준비되어 있어야 합니다.

### 3. 자체 컨테이너 내부 DistilBERT ONNX 추론

```bash
sudo env MINI_CONTAINER_CONFIG="$PWD/config.phi.json" \
  ./bin/capstone-runtime
```

성공 시 JSON 결과의 `phi.status`가 `success`이고 `phi.predictions`에 토큰별 라벨 ID가 표시됩니다. 현재 출력의 `phi.predictions`는 **마스킹된 문장이 아니라 토큰 분류 결과**입니다.

기존 환경의 한 번의 실행에서 입력 토큰 30개, AI 추론 약 **269ms**, 컨테이너 전체 실행 약 **4.24초**를 관측했습니다. 실행 시간은 환경마다 달라집니다.

> **Cgroup 주의:** 일부 Ubuntu 환경에서는 재부팅 후 CPU 컨트롤러 위임 상태가 바뀌어 `cpu.max` 생성에 실패할 수 있습니다. `cat /sys/fs/cgroup/cgroup.subtree_control`로 설정을 확인하고, 권한 및 systemd 관리 정책을 고려해 적절히 구성해야 합니다.

### 4. PHI 탐지 성능 평가

```bash
./bin/phi-eval
```

`tests/phi_ai/evaluation.json`의 가상 의료 문장 10개를 기반으로 엔티티의 **유형과 위치가 모두 일치하는지** 검사합니다.

| 지표 | Go 규칙 기반 | AI + Go 통합 |
| --- | ---: | ---: |
| TP | 9 | 9 |
| FP | 0 | 0 |
| FN | 1 | 1 |
| Precision | 100.00% | 100.00% |
| Recall | 90.00% | 90.00% |
| F1 Score | 94.74% | 94.74% |


본 저장소는 **졸업작품 연구·개발 및 기능 시연을 위한 프로토타입**입니다. 실사용 의료 개인정보 보호 솔루션으로 인증되거나 검증된 제품이 아닙니다.
