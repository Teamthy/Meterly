---
title: "Partner Questionnaire"
subtitle: "What we need to learn before we integrate"
---

# Partner questionnaire

Please answer what you can. "Not sure" and "need to check" are acceptable answers. Anything shared will be treated as confidential under the NDA.

**Partner:** ______________________  **Contact:** ______________________  **Date:** ____________

---

## A. Your company

1. What do you do: manufacture meters, supply or maintain them as a meter asset provider, operate a head-end system, or something else?
2. Which DisCos or areas do you work in?
3. Approximately how many prepaid meters do you have deployed? How many are connected (smart)?
4. Are your meters approved or type-tested by the relevant regulator and standards bodies? Please share certificates.

## B. Meters and connectivity

5. Which meter models can receive credit remotely?
6. How do they connect: GPRS, NB-IoT, RF mesh, PLC or other?
7. Do the meters follow the STS standard? Which version?
8. Can a meter receive credit when it has no mains supply, or only when powered?
9. What happens when a meter is offline or unreachable for hours or days?
10. Can a meter confirm that it applied a credit? How is that confirmation produced and how quickly?
11. Can we read remaining units for auto-recharge?

## C. Your system (head-end / HES)

12. Do you have an API? Is documentation available under NDA?
13. How do clients authenticate (API keys, OAuth, mutual TLS, IP allow-list)?
14. Is there a sandbox or test environment?
15. Can a third party push an STS token to a meter, or does credit go through your own vending system?
16. How do you guard against the same credit being applied twice?
17. What are your rate limits, uptime commitments and support hours?
18. How do you report failures?

## D. Our contract

19. Could you implement Meterly's three-call gateway contract (see `03_INTEGRATION_SPEC`), or would you prefer to give us your API so we write the translator?
20. What would you need from us (time, money, testing) to integrate?
21. Who is the right engineering contact?

## E. Regulation and relationships

22. Which DisCo approvals are needed for a third party to credit your meters?
23. Does the regulator need to be informed or approve a pilot?
24. Are there licensing or registration requirements for a company like Meterly?
25. Are there tariff, debt-recovery or deduction rules that change how much credit a payment produces?

## F. Commercial

26. How do you earn from each top-up today?
27. What commercial arrangement would work for you in a pilot (none, fixed fee, per-vend share)?
28. Do you have exclusivity arrangements with any vendor?
29. Do you want a joint announcement, or should the pilot stay private?

## G. Pilot

30. Can you provide 5 to 10 test meters for 60 days?
31. Is there a suitable estate or area for Phase 2?
32. Who decides whether a pilot can start, and how long does that usually take?

## H. Risks and concerns

33. What worries you most about working with a start-up?
34. What would make you say no?

---

*For Meterly use:* record answers in the partner tracker (see `06_OUTREACH_PLAYBOOK`). Do not store secrets or personal data in the tracker.
