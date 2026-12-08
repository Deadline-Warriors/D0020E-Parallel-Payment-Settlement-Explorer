# Parallel Payment Settlement Simulator

## Product goal
A payment settlement simulator and benchmarking dashboard that lets users test how parallelizing conflict-free payments improves the overall throughput and execution speed compared to sequential processing.

## Links
- [Activity Log](docs/activitylog.md)
- [Backlog](https://github.com/orgs/Deadline-Warriors/projects/2/views/1)
- [Progress board](https://github.com/orgs/Deadline-Warriors/projects/2/views/2)
- [Roadmap](https://github.com/orgs/Deadline-Warriors/projects/2/views/3)

## System architecture
1. **Batch generator:** Produces batches of payments and accounts with starting balances, and ordered transactions from a given seed and configuration.
2. **Dependency analyzer:** Scans the batch for conflicts and dependencies accross payments and accounts and builds a Directed Acyclic Graph (DAG) of the settlement order.
3. **Simulation engine:** Executes the batch of payments according to the ordere defined by the graph and gives out the job to a worker pool for parallel settlement. Also does a baseline sequential settlement for comparison.
4. **Dashboard:** Controls batch generation and worker count, and visualized execution metrics and results.

### System diagram
![System Architecture Diagram](./docs/system_architecture.png)

## Definition of Done (DoD)

### Per-Feature DoD
An issue or feature is considered **Done** when:
- [ ] All acceptance criteria and linked sub-issues/tasks are completed and closed.
- [ ] Unit tests are written for all new logic.
- [ ] Code passes all existing and new tests (including CI pipeline checks).
- [ ] Changes are peer-reviewed and merged into `main` via Pull Request (reviewed by the other pair when pair programming).

### Global DoD
The product is considered **Done** when:
- [ ] Every core user story can be executed end-to-end to completion.
- [ ] Batch generation and simulation runs produce deterministic, reproducible results from a given seed.
- [ ] Parallel execution produces the exact same per-payment outcomes (settled/failed) and final account balances as the sequential runner.
- [ ] Documentation is complete for a clean handover—anyone can clone the repository and run the project locally by following the README.

## AI Usage Policy
From the slides, the group has chosen to go for the option called: "Lite AI". More specifically, this is the policy we have decided on:
- **Search & Ask Mode Only:** AI tools are used primarily like an interactive search engine. We will be utilizing the Zed AI sidebar but keep it strictly in **ASK** mode. 
- **No autonomous agents:** We will not be using any autonomous AI agents and have them write code and instead we will be manually writing the code. 
- **More frontend assistance:** We will use a bit more AI for the frontend but still no agents. AI might be used to help structure and scaffolding in a larger degree than the backend but will still be manually inserted and verified.
