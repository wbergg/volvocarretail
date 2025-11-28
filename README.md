# Volvo car retailchecker
![volvo-logo](https://www.volvocarretail.se/media/aa3lhsfz/volvo.svg)

A tool for searching for used Volvo cars using specific search filters then outputting the results to a Telegram channel.

## Config

A config.json is required to run located in the config/ dir, there is an example file in the config dir that can be used.

Filter category	Options / values

```
Modell (Model)	Alla modeller, XC60, C40, EC40, ES90, EX30, EX30 Cross Country, EX40, EX90, S60, S60 Cross Country, S90, V40, V40 Cross Country, V60, V60 Cross Country, V70, V90, V90 Cross Country, XC40, XC60, XC70, XC90 

Årsmodell (Model Year)	From: 2012, 2013, 2014, 2015, 2016, 2017, 2018, 2019, 2020, 2021, 2022, 2023, 2024, 2025, 2026 — To: 

Anläggning (Facility / Dealer location)	Alla anläggningar, Studio Stockholm, Hammarby Sjöstad, Kista, Kungsängen, Upplands Väsby, Vallentuna, Enköping, Hisings Backa, Sörred 

Drivmedel (Fuel type)	Alla drivmedel, Bensin, Bensin/E85, Diesel, El, Elhybrid, Laddhybrid 

Pris (Price)	From: 50 000, 100 000, 150 000, 200 000, 250 000, 300 000, 350 000, 400 000, 450 000, 500 000, 550 000, 600 000, 650 000, 700 000, 750 000, 800 000, 850 000, 900 000, 950 000, 1 000 000 — To:

Miltal (Mileage / Odometer)	From: 1 000, 2 000, 3 000, … up to 26 000.

Övrigt (Other toggles / “more filters”)	Fyrhjulsdrift, Automat, Dragkrok, Nedsatt pris, Avdragsgill moms, Volvo Selekt, Classic, Köp online, Privatleasing, Företagsleasing 
```

## Running

```
go run volvocarretail.go
```

Tip: Add the program to crontab so that you get regular polls.

### DEBUG mode
```
  -debug
        Turns on debug for telegram
  -stdout
        Turns on stdout rather than sending to telegram
  -telegram-test
        Sends a test message to configured telegram channel
```