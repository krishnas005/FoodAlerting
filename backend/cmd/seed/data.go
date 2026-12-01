package main

type dish struct {
	name, category, foodType string
	rupees                   int64
	image, description       string
	soldOut                  bool
}

var restaurants = []struct {
	owner, name, cuisine, address, description, image string
	dishes                                            []dish
}{
	{
		owner: "Harpreet Kaur", name: "Punjabi Tadka", cuisine: "North Indian",
		address: "12, 100 Feet Road, Indiranagar, Bengaluru", image: "r_north",
		description: "Slow-cooked gravies and fresh breads from the tandoor.",
		dishes: []dish{
			{"Paneer Butter Masala", "Main Course", "veg", 260, "paneer_butter_masala", "Soft paneer in a rich, buttery tomato gravy.", true},
			{"Dal Makhani", "Main Course", "veg", 220, "dal_makhani", "Black lentils simmered overnight.", false},
			{"Paneer Tikka", "Starter", "veg", 240, "paneer_tikka", "Char-grilled paneer with peppers and onion.", false},
			{"Garlic Naan", "Breads", "veg", 60, "garlic_naan", "Tandoor bread brushed with garlic butter.", false},
		},
	},
	{
		owner: "Lakshmi Raman", name: "Dakshin Dosa House", cuisine: "South Indian",
		address: "45, 4th Block, Jayanagar, Bengaluru", image: "r_south",
		description: "Crisp dosas and crunchy vadas from early morning.",
		dishes: []dish{
			{"Masala Dosa", "Tiffin", "veg", 110, "masala_dosa", "Golden dosa filled with spiced potato.", true},
			{"Medu Vada", "Tiffin", "veg", 80, "medu_vada", "Crunchy lentil fritters.", false},
			{"Rava Kesari", "Dessert", "veg", 75, "rava_kesari", "Semolina sweet with saffron and cashew.", false},
		},
	},
	{
		owner: "Imran Qureshi", name: "Hyderabad Biryani Darbar", cuisine: "Hyderabadi",
		address: "8, Road No. 36, Jubilee Hills, Hyderabad", image: "r_biryani",
		description: "Dum biryani sealed and cooked over a slow flame.",
		dishes: []dish{
			{"Veg Dum Biryani", "Biryani", "veg", 240, "veg_biryani", "Basmati layered with vegetables and whole spices.", true},
			{"Double Ka Meetha", "Dessert", "veg", 120, "double_ka_meetha", "Hyderabadi bread pudding with nuts.", false},
			{"Gulab Jamun", "Dessert", "veg", 90, "gulab_jamun", "Warm milk dumplings in cardamom syrup.", false},
		},
	},
}
