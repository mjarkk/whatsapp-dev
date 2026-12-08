const firstNames = [
	"Emma",
	"Liam",
	"Sophie",
	"Noah",
	"Julia",
	"Daan",
	"Mila",
	"Sem",
	"Tess",
	"Lucas",
	"Zoë",
	"Finn",
	"Anna",
	"Levi",
	"Sara",
	"Milan",
]
const lastNames = [
	"de Jong",
	"Jansen",
	"de Vries",
	"van den Berg",
	"Bakker",
	"Visser",
	"Smit",
	"Meijer",
	"de Boer",
	"Mulder",
	"Bos",
	"Vos",
	"Peters",
	"Hendriks",
]

const pick = <T>(items: T[]) => items[Math.floor(Math.random() * items.length)]

export const randomPhoneNumber = () =>
	"+31 6 " + String(Math.floor(Math.random() * 1e8)).padStart(8, "0")

export const randomProfileName = () => `${pick(firstNames)} ${pick(lastNames)}`
