package main // 실행 프로그램은 main 패키지에서 시작

import ( // 여러 개를 import할 때는 괄호로 묶음
	"log"      // 로그 출력용 (시간이 같이 찍힘)
	"net/http" // HTTP 서버 표준 라이브러리

	"jobqueue/internal/api"    // 우리가 만든 api 패키지 (모듈 이름/폴더 경로)
	"jobqueue/internal/job"    // 회원 기록 담당자(Store)
	"jobqueue/internal/worker" // 트레이너(워커)
)

const workerCount = 3 // 트레이너 수 (5단계에서 이 숫자를 바꿔가며 실험)

func main() { // 관장님: 준비하고 문 열기
	store := job.NewStore()         // 회원 기록 담당자를 딱 한 명 둠 (모든 요청이 같이 씀)
	queue := make(chan string, 100) // 대기 명단 (100칸)

	for i := 1; i <= workerCount; i++ { // 트레이너 수만큼 반복
		go worker.Run(i, queue, store) // 빈칸 2: i번 트레이너를 따로 출근시키기
	}

	jobs := api.NewJobHandler(store, queue) // 기록 담당자와 대기 명단을 들려서 데스크 직원 생성
	mux := http.NewServeMux()               // 입구 안내판 (주소 → 담당 함수 연결, Tomcat web.xml의 servlet-mapping 역할)

	mux.HandleFunc("GET /health", api.Health)  // 서버 살아 있는지 확인
	mux.HandleFunc("POST /jobs", jobs.Create)  // 작업 등록 → Create
	mux.HandleFunc("GET /jobs/{id}", jobs.Get) // 작업 조회 → Get ({id}는 주소 속 빈칸)

	log.Println("서버 시작: http://localhost:8080")  // 시작 메시지 출력
	log.Fatal(http.ListenAndServe(":8080", mux)) // 8080 포트로 서버 띄우기 (실패하면 에러 찍고 종료)
}
