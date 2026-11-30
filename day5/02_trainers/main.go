package main // 실행 프로그램은 main 패키지

import ( // 여러 개 import
	"fmt"  // 화면 출력
	"time" // 시간 (잠깐 기다리기, 걸린 시간 재기)
)

// trainer는 대기 명단에서 회원을 한 명씩 불러 PT를 하는 트레이너
// id: 트레이너 번호 (누가 PT 했는지 보이게)
// waitlist: 대기 명단, done: 퇴근 알림판
func trainer(id int, waitlist chan string, done chan bool) {
	for name := range waitlist { // 명단에서 한 명씩 부름 (다른 트레이너와 같은 명단을 같이 봄)
		fmt.Println("  🏋️ 트레이너", id, ":", name, "님 PT 시작") // 수업 시작
		time.Sleep(1 * time.Second)                        // PT 1초
		fmt.Println("  ✅ 트레이너", id, ":", name, "님 PT 끝")   // 수업 끝
	}
	done <- true // 명단이 닫히고 더 부를 사람이 없으면 "끝났어요" 알림
}

func main() { // 관장님
	start := time.Now() // 영업 시작 시각 기록 (나중에 걸린 시간 계산)

	waitlist := make(chan string, 10) // 대기 명단 (10칸)
	done := make(chan bool)           // 퇴근 알림판

	for i := 1; i <= 3; i++ { // i를 1, 2, 3으로 바꿔가며 3번 반복
		go trainer(i, waitlist, done) // 빈칸 1: i번 트레이너를 따로 출근시키기
	}

	members := []string{"민수", "지영", "철호", "지홍", "믹키", "유키"} // 오늘 온 회원 6명 (실험: 트레이너 3명이면 약 2초)
	for _, name := range members {                          // 데스크가 한 명씩 접수
		waitlist <- name                     // 명단에 이름 적기
		fmt.Println("데스크:", name, "님 접수 완료") // 바로 다음 회원 받기
	}
	close(waitlist) // 접수 마감

	for i := 1; i <= 3; i++ { // 트레이너가 3명이니 3번 반복
		<-done // 빈칸 2: 트레이너 한 명의 "끝났어요"를 기다림
	}

	fmt.Println("오늘 영업 끝! 걸린 시간:", time.Since(start).Round(time.Millisecond)) // 시작부터 지금까지 걸린 시간 출력
}
