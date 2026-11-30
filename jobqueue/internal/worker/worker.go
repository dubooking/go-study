package worker // 트레이너(워커)가 일하는 방법을 담는 패키지

import (
	"log"  // 로그 출력 (시간이 같이 찍힘)
	"time" // 잠깐 기다리기

	"jobqueue/internal/job" // 회원 기록 담당자(Store)와 상태값
)

// WorkDuration은 신청서 하나를 처리하는 데 걸리는 시간 (진짜 일 대신 기다리기로 흉내)
const WorkDuration = 3 * time.Second

// Run은 트레이너 한 명이 하루 종일 하는 일
// id: 트레이너 번호, queue: 대기 명단(신청서 번호가 적힘), store: 회원 기록 담당자
// main에서 go worker.Run(...)으로 부르면 따로 출근해서 일함
func Run(id int, queue chan string, store *job.Store) {
	for jobID := range queue { // 대기 명단에서 신청서 번호를 하나씩 부름 (비어 있으면 올 때까지 기다림)
		log.Printf("트레이너 %d: %s번 신청서 시작", id, jobID) // 시작 로그
		time.Sleep(WorkDuration)                     // 일하는 중 (3초)
		store.SetStatus(jobID, job.StatusDone)       // 회원 기록에 "완료" 도장 (3-3에서 만든 함수)
		log.Printf("트레이너 %d: %s번 신청서 완료", id, jobID) // 완료 로그
	}
}
