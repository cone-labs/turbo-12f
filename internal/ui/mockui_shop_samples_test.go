package ui

import (
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// shopSamples are four real-world shops, one per flavour and a plant shop that has a badge word and a long title.
func shopSamples() map[string]rolecontext.MockUISpec {
	return map[string]rolecontext.MockUISpec{
		"bakery": {
			Template: rolecontext.TemplateEcommerce, Mood: "warm", Font: "serif", Brand: "Hearth & Rye",
			Theme: sampleTheme("#f6f1e7", "#ffffff", "#2f2a22", "#625a4d", "#4d6152", "#8a5a2b", "#b45309"),
			Screens: []rolecontext.MockScreen{
				{ID: "bread", Layout: "list", Name: "Bread", Eyebrow: "Christmas pre-orders open. Order online by 18 December for Christmas Eve delivery.", Headline: "Sourdough breads", Tagline: "Every loaf is long fermented for 36 hours, baked in a stone-floor oven before dawn and sold the same morning.", Cta: "View cart",
					Items: []rolecontext.MockItem{
						{Title: "Grain sourdough", Meta: "$9.50"},
						{Title: "San Francisco sourdough", Meta: "$9.00"},
						{Title: "Jalapeño and cheddar tin loaf", Meta: "$12.00"},
						{Title: "Fig and walnut sourdough", Meta: "$10.00"},
						{Title: "Olive and thyme sourdough", Meta: "$9.50"},
						{Title: "Spiced-fruit English muffins (5 pack)", Meta: "$10.00"},
						{Title: "Turmeric tin loaf", Meta: "$9.50"},
						{Title: "Pain au levain", Meta: "$9.00"},
					}},
				{ID: "loaf", Layout: "detail", Name: "Grain sourdough", Eyebrow: "Sourdough", Headline: "Grain sourdough", Tagline: "Our signature loaf. Rye and wholemeal flours, lightly sweetened with molasses and packed with flaxseed, pumpkin, sesame and sunflower seeds. A dense, nutty crumb with plenty of texture.", Cta: "Add to cart",
					Items: []rolecontext.MockItem{
						{Title: "Price", Meta: "$9.50"}, {Title: "Size", Text: "Whole, Sliced"}, {Title: "Weight", Text: "800 g"}, {Title: "Keeps", Text: "5 days in a paper bag, or freeze it sliced for a month"}, {Title: "Collect", Text: "From 7:30, Tuesday to Saturday, at the bakery door on Cuba Street"}, {Title: "Delivery", Text: "Auckland and Waikato, Tuesday and Friday"},
					}},
				{ID: "cart", Name: "Cart", Headline: "Cart", Tagline: "Free delivery on orders over $60.", Cta: "Checkout",
					Items: []rolecontext.MockItem{
						{Title: "Grain sourdough", Text: "Whole loaf", Meta: "$9.50"}, {Title: "San Francisco sourdough", Text: "Sliced", Meta: "$9.00"}, {Title: "Fig and walnut sourdough", Text: "Whole loaf", Meta: "$10.00"},
					}},
			},
		},
		"ceramics": {
			Template: rolecontext.TemplateEcommerce, Mood: "calm", Font: "sans", Brand: "Kiln & Co.",
			Theme: sampleTheme("#f3efe9", "#ffffff", "#232323", "#5d5b57", "#3f5147", "#8c6b4f", "#a65d3f"),
			Screens: []rolecontext.MockScreen{
				{ID: "shop", Layout: "list", Name: "Shop", Eyebrow: "Free postage on orders over $50 within the UK", Headline: "Everyday ceramics", Tagline: "Thrown and glazed by hand in a small studio in Leeds.", Cta: "View all",
					Items: []rolecontext.MockItem{
						{Title: "Stoneware mug", Text: "Speckled oat glaze, 300 ml", Meta: "$28"},
						{Title: "Low serving bowl", Text: "Fits four, dishwasher safe", Meta: "$64"},
						{Title: "Bud vase", Text: "Hand pinched, matt white", Meta: "$38"},
						{Title: "Dinner plate", Text: "27 cm, set of two", Meta: "$72"},
						{Title: "Milk jug", Text: "Pours clean, 400 ml", Meta: "$34"},
						{Title: "Oil bottle", Text: "Cork stopper included", Meta: "Sold out"},
						{Title: "Salt cellar", Text: "With a wooden spoon", Meta: "$26"},
						{Title: "Serving platter", Text: "40 cm, oat glaze", Meta: "$58 was $72"},
					}},
				{ID: "mug", Layout: "detail", Name: "Stoneware mug", Eyebrow: "Mugs", Headline: "Stoneware mug", Tagline: "A generous 300 ml mug with a thumb rest, glazed in a speckled oat white that shows the clay through.", Cta: "Add to cart",
					Items: []rolecontext.MockItem{
						{Title: "Price", Meta: "$28 was $34"}, {Title: "Glaze", Text: "Oat, Moss, Clay"}, {Title: "Size", Text: "300 ml"}, {Title: "Care", Text: "Dishwasher and microwave safe"}, {Title: "Ships", Text: "Within 3 working days from the studio in Leeds"}, {Title: "Returns", Text: "Free within 30 days if it arrives damaged"},
					}},
				{ID: "basket", Name: "Basket", Headline: "Your basket", Cta: "Check out",
					Items: []rolecontext.MockItem{
						{Title: "Stoneware mug", Text: "Oat glaze", Meta: "$56"}, {Title: "Bud vase", Text: "Matt white", Meta: "$38"},
					}},
			},
		},
		"bikes": {
			Template: rolecontext.TemplateEcommerce, Mood: "techy", Font: "sans", Brand: "Torque Cycles",
			Theme: sampleTheme("#ffffff", "#f5f5f5", "#111111", "#595959", "#111111", "#4f46e5", "#e11d48"),
			Screens: []rolecontext.MockScreen{
				{ID: "parts", Layout: "list", Name: "Parts", Headline: "Components", Tagline: "Race-proven parts for road and gravel.", Cta: "View all",
					Items: []rolecontext.MockItem{
						{Title: "Carbon handlebar", Text: "420 mm, 31.8 clamp", Meta: "$189"},
						{Title: "Tubeless tyre 700x32", Text: "Gravel and road", Meta: "$62"},
						{Title: "Ceramic bottom bracket", Text: "BSA threaded", Meta: "$94"},
						{Title: "Clipless pedals", Meta: "$139"},
						{Title: "Aero bottle cage", Text: "Weighs 22 g", Meta: "New"},
						{Title: "Chain wax kit", Text: "Lasts 600 km", Meta: "$29"},
						{Title: "Gravel wheelset", Text: "Tubeless ready, 1,540 g", Meta: "$720"},
						{Title: "Aero saddle", Text: "Carbon rails, 143 mm", Meta: "$159"},
					}},
				{ID: "bar", Layout: "detail", Name: "Handlebar", Eyebrow: "Cockpit", Headline: "Carbon handlebar", Tagline: "Compact drop, 420 mm wide, 31.8 mm clamp. Laid up in Taiwan, tested to 3x the ISO load.", Cta: "Add to cart",
					Items: []rolecontext.MockItem{
						{Title: "Price", Meta: "$189"}, {Title: "Width", Text: "400, 420, 440 mm"}, {Title: "Weight", Text: "218 g"}, {Title: "Warranty", Text: "5 years, covering cracks and delamination"}, {Title: "Shipping", Text: "Ships free within two working days"},
					}},
				{ID: "cart", Name: "Cart", Headline: "Cart", Cta: "Check out",
					Items: []rolecontext.MockItem{
						{Title: "Carbon handlebar", Text: "420 mm", Meta: "$189"}, {Title: "Tubeless tyre 700x32", Text: "Pair", Meta: "$124"}, {Title: "Chain wax kit", Meta: "$29"},
					}},
			},
		},
		"outfit": {
			Template: rolecontext.TemplateEcommerce, Mood: "bold", Font: "sans", Brand: "North Quay",
			Theme: sampleTheme("#ffffff", "#f5f5f5", "#222222", "#5c5c5c", "#111111", "#2f2b2a", "#5f6b3c"),
			Screens: []rolecontext.MockScreen{
				{ID: "all", Layout: "list", Name: "Shop", Headline: "Products", Cta: "View cart",
					Items: []rolecontext.MockItem{
						{Title: "Allied down hooded jacket", Meta: "$545.00"},
						{Title: "Tapered wool pants", Meta: "$211.00"},
						{Title: "Standard crew sweatshirt", Meta: "$128.00"},
						{Title: "Merino open polo", Meta: "$211.00"},
						{Title: "Boa fleece zip jacket", Meta: "$218.00"},
						{Title: "Cafe long-sleeve tee", Meta: "$70.00"},
						{Title: "Flannel work shirt", Meta: "Sold out"},
						{Title: "Chambray overshirt", Meta: "$204.00"},
					}},
				{ID: "jacket", Layout: "detail", Name: "Jacket", Headline: "Allied down hooded jacket", Tagline: "A packable down jacket cut roomy through the body, with a storm hood and a two-way zip.", Cta: "Add to cart",
					Items: []rolecontext.MockItem{
						{Title: "Price", Meta: "$545.00"}, {Title: "Size", Text: "XS, S, M, L, XL, XXL"}, {Title: "Fill", Text: "800 down"}, {Title: "Care", Text: "Machine wash cold, tumble dry low with two dryer balls"}, {Title: "Shipping", Text: "Free over $250"},
					}},
				{ID: "cart", Name: "Cart", Headline: "Cart", Cta: "Check out",
					Items: []rolecontext.MockItem{
						{Title: "Allied down hooded jacket", Text: "M", Meta: "$545.00"},
					}},
			},
		},
		"plants": {
			Template: rolecontext.TemplateEcommerce, Mood: "festive", Font: "rounded", Brand: "Leaf Society",
			Theme: sampleTheme("#fdf8f1", "#ffffff", "#1d2b20", "#4b5b4e", "#1f6f43", "#b45309", "#c2410c"),
			Screens: []rolecontext.MockScreen{
				{ID: "plants", Layout: "list", Name: "Plants", Eyebrow: "Free delivery on orders over $60", Headline: "Easy houseplants", Tagline: "Healthy, potted and posted in recycled packaging.", Cta: "View cart",
					Items: []rolecontext.MockItem{
						{Title: "Monstera deliciosa", Text: "Medium, 40 cm", Meta: "$48"},
						{Title: "Snake plant", Text: "Low light, hard to kill", Meta: "Sale"},
						{Title: "Pothos in a terracotta pot", Meta: "$22"},
						{Title: "Rubber plant", Text: "Glossy leaves", Meta: "$36"},
					}},
				{ID: "cart", Name: "Cart", Headline: "Cart", Cta: "Checkout",
					Items: []rolecontext.MockItem{{Title: "Monstera deliciosa", Text: "Medium", Meta: "$48"}, {Title: "Pothos in a terracotta pot", Meta: "$22"}}},
			},
		},
	}
}

// shopWorstCase is the page a real catalogue produces: unbreakable names, a missing price, seven items, a very long brand.
func shopWorstCase() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateEcommerce, Mood: "playful", Font: "display", Brand: "The Extraordinarily Long-Named Pottery and Preserves Company of Wellington",
		Theme: sampleTheme("#fff7ed", "#ffffff", "#431407", "#7c2d12", "#c2410c", "#9a3412", "#ca8a04"),
		Screens: []rolecontext.MockScreen{
			{ID: "all-products-and-seasonal-gift-boxes", Layout: "list", Name: "All products and seasonal gift boxes", Eyebrow: "Orders placed before the twentieth of December arrive before Christmas anywhere in New Zealand and Australia", Headline: "Handmade preserves, pickles and pottery for the whole family table", Tagline: "Small batches, big flavours, and packaging that is entirely compostable or returnable for a refund on your next order.", Cta: "Open your shopping basket",
				Items: []rolecontext.MockItem{
					{Title: "Supercalifragilisticexpialidocious-handmade-ceramic-teapot-set-of-four", Text: "Includes lid, strainer and four matching cups with a hand-painted fern", Meta: "$1,249.00 per set"},
					{Title: "Jam"},
					{Title: "Seasonal fruit preserve", Text: "A very long description that keeps going well past two lines so the row has to give it room without pushing the neighbours around", Meta: "$8"},
					{Title: "Pickled beetroot", Meta: "From $7.50"},
					{Title: "Chilli oil", Meta: "Sold out"},
					{Title: "Gift box for two", Meta: "Limited"},
					{Title: "Honey", Meta: "$16"},
				}},
			{ID: "product-detail-page", Layout: "detail", Name: "Product", Eyebrow: "Gift boxes", Headline: "Supercalifragilisticexpialidocious-handmade-ceramic-teapot-set-of-four", Tagline: "Hand thrown in Wellington from a local red clay and finished with a food-safe glaze that is fired twice for strength.", Cta: "Add this set to your shopping basket",
				Items: []rolecontext.MockItem{
					{Title: "Price", Meta: "$1,249.00"}, {Title: "Contents", Text: "One teapot with lid, one strainer, four cups, one tray and a card"}, {Title: "Dimensions of the largest piece", Text: "24 cm wide, 18 cm tall"}, {Title: "Origin", Text: "Wellington"},
				}},
			{ID: "stockists", Layout: "list", Name: "Stockists", Headline: "Where to find us", Items: []rolecontext.MockItem{{Title: "Wellington market", Meta: "$0"}}},
			{ID: "journal", Layout: "list", Name: "Journal", Headline: "Journal", Items: []rolecontext.MockItem{{Title: "Making quince paste", Meta: "$0"}}},
			{ID: "delivery", Layout: "list", Name: "Delivery and returns", Headline: "Delivery", Items: []rolecontext.MockItem{{Title: "Rural delivery", Meta: "$12"}}},
			{ID: "your-shopping-basket", Name: "Your shopping basket", Headline: "Your shopping basket for this order", Cta: "Continue to secure checkout",
				Items: []rolecontext.MockItem{
					{Title: "Supercalifragilisticexpialidocious-handmade-ceramic-teapot-set-of-four", Text: "Includes lid, strainer and four matching cups", Meta: "$1,249.00"}, {Title: "Honey", Text: "Raw clover, 500 g jar", Meta: "$16.00"},
				}},
		},
	}
}
