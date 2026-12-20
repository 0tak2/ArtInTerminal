# Art in Terminal

문화유산 3D 모델을 컬러 ASCII 문자로 감상하는 Go 터미널 뷰어입니다.
tcell의 문자 셀 출력 및 마우스 입력 기능을 이용하며, 3D 렌더링은 Go로 구현합니다.

## 렌더링 예시

### 경복궁 곤룡포(왕)

![경복궁 곤룡포를 컬러 ASCII로 렌더링한 터미널 화면](docs/images/gollyongpo.png)

### 금동미륵보살반가사유상(1962-2)

![금동미륵보살반가사유상을 컬러 ASCII로 렌더링한 터미널 화면](docs/images/pensive-bodhisattva.png)

## 실행

Go 1.24 이상이 필요합니다.

```sh
make
./art-in-terminal
```

```sh
./art-in-terminal -list
./art-in-terminal -model demo
./art-in-terminal -models /path/to/models
```

True Color 지원 터미널에서는 RGB를 직접 사용합니다. 그 외에는 tcell이 지원하는
팔레트에서 가까운 색을 선택합니다. `TERM`이 정상 설정된 xterm 호환 터미널을 사용하면
마우스 및 트랙패드의 버튼 드래그와 스크롤을 사용할 수 있습니다.

| 입력 | 동작 |
| --- | --- |
| 방향키 / WASD | 회전 |
| 왼쪽 버튼 드래그 | 회전 |
| 스크롤 / + / - | 확대·축소 |
| Space | 자동 회전 |
| Tab | 갤러리 목록 |
| [ / ] | 이전·다음 모델 |
| C | 컬러·흑백 전환 |
| R | 시점 초기화 |
| Q / Ctrl+C | 종료 |

갤러리 목록에서 방향키로 모델을 선택하고 Enter로 열 수 있습니다.

## 새로운 문화유산 모델 추가

모델마다 `assets/models/<모델-id>/` 디렉터리를 생성합니다.
`model.json`을 읽어 목록을 구성하므로 여러 모델을 추가할 때 앱의 소스를 수정할 필요가 없습니다.

```text
assets/models/gollyongpo/
├── model.json
├── model.obj
├── model.mtl
└── textures/
    └── basecolor.png
```

```json
{
  "name": "경복궁 곤룡포(왕)",
  "source": "국가유산청 국가유산 디지털 서비스 https://digital.khs.go.kr/heritage/catalogDetail.do?id=13984207401787107785&type=1",
  "license": "공공누리 제1유형",
  "model": "model.obj"
}
```

### FBX 또는 다른 원본 형식 변환

1. 국가유산 원본 ZIP을 내려받아 압축을 해제합니다.
2. Blender에서 모델 파일을 불러오고, 재질의 Base Color 이미지가 연결되어 있는지 확인합니다.
3. 필요한 경우 LOD 중 하나를 선택하고, Y가 위쪽인 Wavefront OBJ로 내보냅니다.
   UV 좌표, 법선, 재질 및 삼각형 메시를 포함하도록 설정합니다.
4. PNG 또는 JPEG 베이스 컬러 텍스처를 모델 폴더에 복사합니다.
   MTL의 `map_Kd`에 모델 폴더 기준 상대 경로를 지정합니다.
5. 위와 같이 `model.json`을 작성한 뒤 앱의 갤러리에서 모델을 선택합니다.

메시는 정규화된 카메라 좌표에 배치되며 OBJ의 여러 메시, 재질, UV 좌표, 법선을 지원합니다.
현 렌더러는 베이스 컬러와 방향성 조명을 사용하고, 노멀 맵, 메탈릭 맵, 스켈레탈 애니메이션은 사용하지 않습니다.

### 시드 데이터

- 원본: [경복궁 곤룡포(왕)](https://digital.khs.go.kr/heritage/catalogDetail.do?id=13984207401787107785&type=1)
- 제공 기관: 국가유산청
- 원본 형식: FBX/PNG
- 이용 조건: [공공누리 제1유형](https://digital.khs.go.kr/service/instructionsForUse3.do)

경복궁 곤룡포(왕)이 기본 시드 모델입니다. 원본 FBX에서 11,058개의 삼각형 메시를 OBJ로
변환했고, 원본 베이스 컬러 PNG(2048 × 2048)를 연결했습니다.
출처는 국가유산청 국가유산 디지털 서비스이며, 공공누리 제1유형 자료를 변환하여 이용합니다.

금동미륵보살반가사유상(1962-2)도 갤러리에서 선택할 수 있습니다.

- 원본: [국가유산청 서라벌 천년왕경 금동반가사유상](https://www.data.go.kr/data/15165224/fileData.do)
- 이용 조건: 공공누리 제1유형
- 경량화: 원본 Cage 메시에서 36,376개의 삼각형을 11,000개로 줄이고 UV를 유지
- 텍스처: 원본 베이스 컬러 PNG(1024 × 1024)
- 모델 ID: `pensive-bodhisattva`

원본 고해상도 FBX는 배포용 데이터에 포함하지 않으며, 경량화된 OBJ와 베이스 컬러
텍스처만 갤러리에 추가합니다.

렌더러 검증용 체크무늬 큐브도 갤러리에 포함되어 있습니다.

## 검증

```sh
make test
```
