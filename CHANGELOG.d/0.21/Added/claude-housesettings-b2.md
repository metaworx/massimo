- A settings run: `POST /api/v1/cubes/{sn}/config/plan` and `…/config/run` send changes to many rooms,
  one room at a time under the radio budget, waiting and resuming by itself; `DELETE` aborts it.
