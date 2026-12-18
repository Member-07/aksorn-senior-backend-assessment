# Technical Note

## 1. Design decision

Describe one decision in your implementation, why you chose it, and its tradeoff.

#### answer
  - ทำการ insert อย่างเดียวเพื่อลดความซับซ้อนในการเขียนข้อมูลและยังเป็น Source of Truth
#### tradeoff
  - Performance และ Memory Usage ที่ใช้ตอนอ่านจะใหญ่และนานมากขึ้นตามจำนวน attempt ของผู้เรียนคนนั้นเพราะปัจจุบันในโค้ดตอนนี้คำนวณในนี้เลย

## 2. Design questions

Brief answers are sufficient. No additional implementation is required.

### Retried requests

How would you enforce globally unique attempt IDs, return the original result for an identical replay, and return 409 for different content under the same ID? Consider simultaneous requests with the same ID.

#### answer
  - เพิ่ม UNIQUE (attempt_id) constraint ใน PostgreSQL ให้ DB ช่วยเช็ค
  - ใช้ ON CONFLICT DO NOTHING แล้ว SELECT แถวเดิมมาเทียบ learner_id, course_id, lesson_id, score
  - ข้อมูลต่าง -> คืน 409 Conflict ไม่แก้ข้อมูลเดิม
  - ข้อมูลตรงหมด -> คืนผลเดิมไม่ insert ซ้ำ

### Concurrent requests

Two attempts with distinct IDs and scores of 90 and 70 arrive simultaneously for the same learner and lesson.

Can your implementation lose the higher score? What could a simultaneous progress read observe? What should a new read return after both writes have committed? Is any protection needed?

#### answer 
 - ข้อมูลจะไม่หาย
 - ตอนเริ่ม query จึงอาจเห็น null, 70, หรือ 90 แต่จะไม่เห็นข้อมูลที่ยังไม่ commit
 - หลังทั้งคู่ commit แล้วจะเห็นทั้ง 2 แถว และคืน best_score: 90 เสมอ
 - ไม่จำเป็นต้องป้องกันเคสนี้เพิ่ม

### Redis

Suppose attempt history grows and progress reads become slow.

Would you use Redis? What would you store, how would it stay consistent with PostgreSQL, and what would happen if Redis were unavailable or its data were lost? An alternative approach is welcome.

#### answer
  - อย่างแรกคิดว่าจะเริ่มจากการ optimize sql ก่อน โดยการย้ายจากการคิด BestScore ไปไว้ใน sql MAX(score)
  - เพิ่ม index ตาม where condition เช่น (learner_id, course_id, lesson_id)
  - ถ้ายังรู้สึกว่ายังมี request เข้ามาเยอะเกินไปและทำให้ช้าก็ค่อยใช้ redis โดยเก็บ key learner_id, course_id และข้อมูล json ทั้งชุดที่ต้องการ
  - การแคชจะทำโดยการเซ็ต TTL ไว้ไม่นานมากและจะลบแคชตอนมีการ insert เฉพาะ key ที่ตรง และแคชใหม่ตอนเรียกดึงข้อมูลไปใช้
  - ถ้าข้อมูลหายจะทำการไปดึงจาก DB มา

## 3. Limitations and production readiness

List any limitations or unfinished work, and what you would verify before production use.

#### answer
  - ถ้าเป็นในโค้ดชุดนี้ต้อง Implement เพิ่มให้ครบ ((UNIQUE attempt_id),sql (MAX(score)))
  - End to End test
  - Integration test
  - Performance test, Load test and set up spec (CPU, Mem, Pod)
  - Check database schema
  - Check version for deployment
  - Document and runbook for dev

## 4. Time and AI tools

Time spent: 2 hours 30 min

AI tools used:
    - Antigravity for generate unit test, check condition and summary document
    - Chatgpt for translate some context
