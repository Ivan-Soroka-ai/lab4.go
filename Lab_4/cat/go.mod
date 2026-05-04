module lab4/cat

go 1.25.7
require lab4/mammal v0.0.0
require lab4/animal v0.0.0

replace lab4/mammal => ../mammal
replace lab4/animal => ../animal
