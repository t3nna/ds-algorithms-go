package main

var tree = &BinaryNode[int]{
	value: 20,
	left: &BinaryNode[int]{
		value: 10,
		left: &BinaryNode[int]{
			value: 5,
			right: &BinaryNode[int]{value: 7},
		},
		right: &BinaryNode[int]{value: 15},
	},
	right: &BinaryNode[int]{
		value: 50,
		left: &BinaryNode[int]{
			value: 30,
			left:  &BinaryNode[int]{value: 29},
			right: &BinaryNode[int]{value: 45},
		},
		right: &BinaryNode[int]{value: 100},
	},
}

var tree2 = &BinaryNode[int]{
	value: 20,
	left: &BinaryNode[int]{
		value: 10,
		left: &BinaryNode[int]{
			value: 5,
			right: &BinaryNode[int]{value: 7},
		},
		right: &BinaryNode[int]{value: 15},
	},
	right: &BinaryNode[int]{
		value: 50,
		left: &BinaryNode[int]{
			value: 30,
			left: &BinaryNode[int]{
				value: 29,
				left:  &BinaryNode[int]{value: 21},
			},
			right: &BinaryNode[int]{
				value: 45,
				right: &BinaryNode[int]{value: 49},
			},
		},
	},
}
