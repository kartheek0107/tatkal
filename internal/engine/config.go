package engine

type Passenger struct {
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Gender string `json:"gender"` // M/F
	Berth  string `json:"berth"`  // LB, MB, UB, etc.
}

type BookingConfig struct {
	Username    string      `json:"username"`
	Password    string      `json:"password"`
	FromStation string      `json:"from"`
	ToStation   string      `json:"to"`
	Date        string      `json:"date"` // YYYYMMDD
	TrainNo     string      `json:"train_no"`
	Class       string      `json:"class"` // 3A, 2A, CC
	Passengers  []Passenger `json:"passengers"`
	Payment     string      `json:"payment_method"` // UPI / WALLET
}
