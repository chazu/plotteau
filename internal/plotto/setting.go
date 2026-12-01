package plotto

import "math/rand/v2"

// Setting is a card that puts the plot in a time, a place and a trade. The
// situations of the book are of 1928. A setting makes the writer translate
// them.
type Setting struct {
	Era     string `json:"era,omitempty"`
	Place   string `json:"place,omitempty"`
	Trade   string `json:"trade,omitempty"`
	Texture string `json:"texture,omitempty"`
}

// SettingFields are the names of the lines of a setting card, in sequence.
var SettingFields = []string{"Era", "Place", "Trade", "Texture"}

// Empty reports whether the card has no line.
func (s Setting) Empty() bool { return s == Setting{} }

// Lines returns the lines of the card that have a value: label and value.
func (s Setting) Lines() [][2]string {
	var out [][2]string
	for i, v := range []string{s.Era, s.Place, s.Trade, s.Texture} {
		if v != "" {
			out = append(out, [2]string{SettingFields[i], v})
		}
	}
	return out
}

// Field returns line i of the card.
func (s Setting) Field(i int) string {
	return [...]string{s.Era, s.Place, s.Trade, s.Texture}[i]
}

// SetField gives line i of the card a value.
func (s *Setting) SetField(i int, v string) {
	*[...]*string{&s.Era, &s.Place, &s.Trade, &s.Texture}[i] = v
}

// DealSetting deals a full card.
func DealSetting(rng *rand.Rand) Setting {
	var s Setting
	for i := range SettingFields {
		s.Redeal(rng, i)
	}
	return s
}

// Redeal deals line i of the card again. The new value is not the old one.
func (s *Setting) Redeal(rng *rand.Rand, i int) {
	deck := settingDecks[i]
	old := s.Field(i)
	for {
		v := deck[rng.IntN(len(deck))]
		if v != old {
			s.SetField(i, v)
			return
		}
	}
}

var settingDecks = [4][]string{settingEras, settingPlaces, settingTrades, settingTextures}

var settingEras = []string{
	"the last winter of a long war",
	"the first year after a revolution",
	"a boom year, just before the crash",
	"the week of a total eclipse",
	"a drought summer in the 1930s",
	"the 1890s, when the telephone is new",
	"the 1970s, during a fuel shortage",
	"the present day, in the off-season",
	"twenty years from now, after the sea has risen",
	"a plague year, with the roads closed",
	"the Bronze Age, at the end of a trade route",
	"the year the railway arrives",
	"the year the mine closes",
	"an election month in a divided country",
	"the 1950s, at the height of a spy scare",
	"a festival week that comes once in twelve years",
	"the months after a great fire",
	"a long peace that everyone knows is about to end",
	"the 1920s, under prohibition",
	"the late Middle Ages, in a year of pilgrimage",
	"a generation after first contact",
	"the 1980s, on the night of a blackout",
	"the Regency, in the marriage season",
	"the far future, when the old machines still half work",
	"a gold rush, in its second and meaner year",
	"the summer the dam is filled",
	"an occupation, in its quiet middle years",
	"the Edo period, on the great road",
	"the final season of a failing theatre",
	"the 1960s, during a newspaper strike",
	"the age of sail, in the hurricane months",
	"the hour before a long-planned wedding, told over one day",
	"a century ago, in the first days of radio",
	"the year a comet is expected",
	"the end of an empire, in a distant province",
	"the week the census takers come",
}

var settingPlaces = []string{
	"a border town with two languages",
	"a lighthouse island that has a ferry twice a week",
	"a night train that crosses a continent",
	"a salt marsh village behind a sea wall",
	"a research station on the ice",
	"a market city built on canals",
	"a grand hotel in its last season",
	"a mining camp high above the tree line",
	"a river boat that carries a travelling show",
	"a monastery that takes paying guests",
	"a suburb that was built in one year",
	"a container port that never closes",
	"a desert caravan town at a dry well",
	"a boarding school during the holidays",
	"a tenement where everyone shares one stair",
	"a vineyard at harvest",
	"a space habitat with a ring of farms",
	"a spa town where the rich come to recover",
	"a fishing fleet far from home",
	"an embassy in a city under curfew",
	"a film studio back lot",
	"a hill fort that guards a pass",
	"an orchard valley cut off by floods",
	"a university town in examination week",
	"a racecourse and the stables behind it",
	"a hospital ship",
	"a street of workshops in an old quarter",
	"a plantation house and its outbuildings",
	"an apartment block with a broken lift",
	"a circus in winter quarters",
	"a pilgrim road and its inns",
	"a small airport in a storm",
	"a logging town at the end of the line",
	"a royal court in exile",
	"a tea house on a mountain road",
	"a roadside motel between two cities",
	"a walled garden that belongs to a ruined house",
	"a department store before the sales",
}

var settingTrades = []string{
	"a customs clerk",
	"a piano tuner",
	"a midwife",
	"a land surveyor",
	"a forger of documents",
	"a ferry pilot",
	"a beekeeper",
	"a court interpreter",
	"a debt collector",
	"a glassblower",
	"a wedding photographer",
	"a locksmith",
	"a travelling dentist",
	"a tax inspector",
	"a seed merchant",
	"a ghost writer",
	"a night nurse",
	"a cartographer",
	"a bookmaker",
	"a restorer of paintings",
	"a radio operator",
	"a funeral director",
	"a ship's cook",
	"a schoolteacher in a one-room school",
	"a horse dealer",
	"a telephone operator",
	"a water diviner",
	"a tailor who makes uniforms",
	"an auctioneer",
	"a probation officer",
	"a tour guide",
	"a clockmaker",
	"a long-distance lorry driver",
	"a village pharmacist",
	"a stage manager",
	"an insurance investigator",
	"a pearl diver",
	"a census taker",
	"a translator of love letters",
	"a keeper of an archive",
}

var settingTextures = []string{
	"all of it happens during a heatwave",
	"nobody in the story tells a direct lie",
	"the story is told over a single night",
	"everything important is said in writing",
	"it rains in each scene but the last",
	"each scene has a meal in it",
	"the protagonist is never alone",
	"a child sees each key event",
	"the weather is always about to break",
	"money is never named, but it is in each scene",
	"an animal has a part in each turn of the plot",
	"the telephone, or the post, always comes too late",
	"each character wants to leave the town",
	"the story goes backward from the ending",
	"a song or a tune comes back three times",
	"all of it happens in public, with people watching",
	"somebody is always counting something",
	"no scene is inside a house",
	"each promise in the story is kept, to bad effect",
	"an object goes from hand to hand through the whole plot",
	"the protagonist is the last person to learn each fact",
	"the story is told by a person who was not there",
	"a clock or a deadline is in view the whole time",
	"nobody says the word “love”",
	"each scene ends with a door",
	"the season changes at the middle of the story",
	"the dead have as much to say as the living",
	"all the characters are tired",
	"a rumour does more than any act",
	"the same room is seen three times, changed each time",
}
