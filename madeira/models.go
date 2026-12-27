package main

import (
	"embed"

	"github.com/kjkrol/gram/model"
)

// how many pixels a side a model's photograph is taken at
const modelPx = 64

//go:embed models/*.glb
var modelFiles embed.FS

// mesh is the model of that name, gram-madeira-square's made in Blender, a unit there a metre
func mesh(name string) model.Mesh {
	return model.MustFS(modelFiles, "models/"+name+".glb")
}
