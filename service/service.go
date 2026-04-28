package service

import "errors"



type Appointment struct{
	CarNumber int
	Owner string
	WorkType string
}
type AllApointments struct{
	Appointments []Appointment
}


func (all *AllApointments)CreateAppointment (number int, owner string, worktype string) (*Appointment, error){

	if number == 0 {
		return nil, errors.New(" Отсутствует номер машины ")
	}
	if owner == "" {
		return nil, errors.New(" Отсутствует имя владельца")
	}

	if worktype == "" {
		return nil, errors.New(" Укажите тип услуги")
	}
	if worktype != "Диагностика" && worktype != "То" && worktype != "Ремонт"{

		return nil, errors.New(" Нет указанной услуги")
	}
	
	newAppointment := Appointment{
		CarNumber: number,
		Owner: owner,
		WorkType: worktype,
	}
	all.Appointments = append(all.Appointments, newAppointment)

	return &newAppointment , nil
}

func (all *AllApointments)FindAppointment (number int) (*Appointment, error){
	for _, a := range all.Appointments{
		if number == a.CarNumber{
			return &a,nil
		} 
	}
	return nil, errors.New("Данной записи нет")
}


func (all *AllApointments)CancelAppointment (number int)error{
	if number == 0{
		return errors.New("Нельзя указывать пустой номер")
	}
	_, err := all.FindAppointment(number)
	if err != nil{
		return err
	}

	for i, a := range all.Appointments{
		if a.CarNumber == number{
			all.Appointments = append(all.Appointments[:i], all.Appointments[i+1:]...)
		}
	}
	return nil

}

