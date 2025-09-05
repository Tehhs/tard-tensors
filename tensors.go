package tardtensors

type Tensor[T any] struct { 
	Shape []int
	Data []T
}

type TardTensorProcessor[T any] interface {

	//Tensor addition
	Add(Tensor[T], Tensor[T]) Tensor[T]

	//Tensor Multiply
	Mul(Tensor[T], Tensor[T]) Tensor[T]

}

type CPUTardTensor struct {
	TardTensorProcessor[float64]
}

func(p CPUTardTensor) Add(t1 Tensor[float64], t2 Tensor[float64]) Tensor[float64] {
	//Check for shape 

	//Add tensors, make new tensor 

	//Return epic tensor 

	return Tensor[float64]{} 
}


func(p CPUTardTensor) Mul(t1 Tensor[float64], t2 Tensor[float64]) Tensor[float64] {
	//Check for shape 

	//Multiply tensors, make new tensor 

	//Return epic tensor 
	
	return Tensor[float64]{} 
}
