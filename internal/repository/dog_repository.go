package repository

import "context"

type DogRepository interface{
	List(ctx context.Context)()
}

func (r Repository)List(ctx context.Context){

}