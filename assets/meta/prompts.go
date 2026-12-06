// Package meta описывает, как были получены картинки игры.
package meta

// Style — общая часть промпта для иконок отсеков.
const Style = "flat vector game icon, single centered symbol, dark navy background, neon line art, clean bold shapes, no text, no letters, no watermark"

// Prompts — описания картинок: имя файла (без расширения) → промпт для `freeai image`.
// Иконки генерировались размером 512x512 с добавлением Style, фон и заставка 1344x768.
var Prompts = map[string]string{
	"mod_lichen":       "glowing green moss sprouts with curly tendrils",
	"mod_lichen2":      "dense cluster of glowing green moss with many curly tendrils",
	"mod_chem":         "laboratory flask with green liquid turning into blue bubbles",
	"mod_chem2":        "two laboratory flasks with green liquid producing blue bubbles",
	"mod_airfilter":    "ventilation fan with blue air flow lines",
	"mod_biocollector": "glass incubation capsule with a purple insect-like drone inside",
	"mod_uraniummine":  "mining cart full of glowing orange ore with radiation sign",
	"mod_reactor":      "compact nuclear reactor core with yellow lightning bolts",
	"mod_heatgen":      "furnace burning green biomass, yellow lightning bolt",
	"mod_foundry":      "molten metal pouring into an ingot mold, white ingots",
	"mod_foundry2":     "two molten metal streams pouring into ingot molds",
	"mod_rocketworks":  "robotic arm assembling a red rocket",
	"mod_nukearmory":   "orange warhead cone with radiation trefoil",
	"mod_sensor":       "radar screen with a purple alien drone silhouette and a question mark",
	"mod_erepair":      "yellow wrench with a lightning bolt",
	"mod_laser":        "laser cannon firing a bright yellow beam",
	"mod_launcher":     "red rocket in a launch silo",
	"mod_thermite":     "burning green spider-shaped mine",
	"mod_shield":       "glowing yellow energy shield emblem",
	"mod_pod":          "purple drop pod capsule falling with flames",
	"mod_satellite":    "small battle satellite with antennas, white and grey",
	"mod_espionage":    "green spy goggles with spiral lenses",
	"mod_intercept":    "satellite dish emitting yellow waves",
	"mod_repair":       "grey wrench",
	"mod_repair2":      "two crossed grey wrenches with a blue gear",
	"mod_counterspy":   "green crossed-out goggles",
	"mod_lock":         "circular airlock hatch with rainbow concentric rings",
	"mod_drill":        "rotating drill bit",
	"mod_vibro":        "sonic vibration cannon with ripple waves",
	"mod_explosive":    "red dynamite bundle with a fuse spark",
	"bg_space":         "deep space background, distant nebula in dark blue and violet, faint stars, asteroid belt silhouettes, no text, no planets in center, painterly game background",
	"title":            "key art for a sci-fi strategy game: two armored mining stations on asteroids facing each other across space, rockets and laser beams between them, orange and teal palette, no text",
}
