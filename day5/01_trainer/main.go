package main // 실행 프로그램은 main 패키지

import ( // 여러 개 import
	"fmt"  // 화면 출력
	"time" // 시간 (잠깐 기다리기용)
)

// trainer는 대기 명단에서 회원을 한 명씩 불러 PT를 하는 트레이너
// waitlist: 대기 명단 (회원 이름이 들어 있는 channel)
// done: 퇴근 알림판 (명단이 다 끝나면 "끝났어요"를 보냄)
func trainer(waitlist chan string, done chan bool) {
	for name := range waitlist { // 명단에서 한 명씩 꺼냄 (명단이 비면 다음 사람 올 때까지 기다림, 명단이 닫히면 반복 끝)
		fmt.Println("  🏋️ 트레이너:", name, "님 PT 시작") // 수업 시작
		time.Sleep(1 * time.Second)                // PT 1초 걸린다고 가정 (실제로는 오래 걸리는 작업)
		fmt.Println("  ✅ 트레이너:", name, "님 PT 끝")   // 수업 끝
	}
	done <- true // 명단이 다 끝났으니 관장님께 "끝났어요" 알림
}

func main() { // 관장님: 준비하고 문 열기
	waitlist := make(chan string, 10) // 대기 명단 만들기 (최대 10명까지 적을 수 있는 종이)
	done := make(chan bool)           // 트레이너 퇴근 알림판 만들기

	go trainer(waitlist, done) // 빈칸 1: 트레이너를 goroutine으로 출근시키기 (따로 일하게 함)

	members := []string{"민수", "지영", "철호"} // 오늘 온 회원 3명 (slice = 여러 값을 순서대로 담은 목록)
	for _, name := range members {        // 회원을 한 명씩 데스크에서 받음
		waitlist <- name                     // 빈칸 2: 대기 명단에 이름 적기
		fmt.Println("데스크:", name, "님 접수 완료") // 데스크는 바로 다음 회원을 받음
	}
	close(waitlist) // 오늘 접수 마감: 명단 닫기 (트레이너의 for가 끝날 수 있게)

	<-done                  // 트레이너가 "끝났어요" 보낼 때까지 관장님이 기다림
	fmt.Println("오늘 영업 끝!") // 모두 끝나면 마무리
}
