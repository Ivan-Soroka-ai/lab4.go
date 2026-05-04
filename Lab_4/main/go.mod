module lab4/main

go 1.25.7

require (
	lab4/animal v0.0.0
	lab4/cat v0.0.0
	lab4/dog v0.0.0-00010101000000-000000000000
	lab4/mammal v0.0.0
)

replace lab4/animal => ../animal

replace lab4/mammal => ../mammal

replace lab4/cat => ../cat

replace lab4/dog => ../dog
