package main

import (
	"fmt"
	"os"
	"path"

	share "github.com/western/fiberinterstate/share6"

	"github.com/gofiber/fiber/v3"
	fis "github.com/western/fiberinterstate"
)

// ---------------------------------------------------------------------------------------------------------

func GetTestGet(c fiber.Ctx) error {

	key := c.Query("key")

	// --------------------------------------------------------------------------

	res, err := fis.Get(key)
	if err != nil {

		share.EventLogAdd("GetTestGet", "Error: "+err.Error())

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"code": 500,
		})
	}

	share.EventLogAdd("GetTestGet", "res: "+res)

	return c.JSON(fiber.Map{
		"res": res,
	})
}

func GetTestSet(c fiber.Ctx) error {

	key := c.Query("key")

	value := c.Query("value")

	// --------------------------------------------------------------------------

	err := fis.Set(key, value)
	if err != nil {

		share.EventLogAdd("GetTestSet", "Error: "+err.Error())

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"code": 500,
		})
	}

	share.EventLogAdd("GetTestSet", "key: "+key+" value: "+value)

	return c.JSON(fiber.Map{
		"code": 200,
	})
}

func GetTestDel(c fiber.Ctx) error {

	key := c.Query("key")

	// --------------------------------------------------------------------------

	err := fis.Delete(key)
	if err != nil {

		share.EventLogAdd("GetTestDel", "Error: "+err.Error())

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"code": 500,
		})
	}

	share.EventLogAdd("GetTestDel", "key: "+key)

	return c.JSON(fiber.Map{
		"code": 200,
	})
}

// ---------------------------------------------------------------------------------------------------------

func main() {

	dbTestPath := path.Join(os.TempDir(), "db_test")

	if _, err := os.Stat(dbTestPath); err != nil {
		if err := os.MkdirAll(dbTestPath, os.ModePerm); err != nil {
			panic(err)
		}
	}

	// --------------------------------------------------------------------------

	app := fiber.New()

	app.Use(fis.New(fis.Config{

		App:             app,
		BadgerDirectory: dbTestPath,
		LogEnable:       true,
	}))

	// --------------------------------------------------------------------------

	app.Get("/api/test/get", GetTestGet)
	app.Get("/api/test/set", GetTestSet)
	app.Get("/api/test/del", GetTestDel)

	// --------------------------------------------------------------------------

	err := app.Listen(":3000", fiber.ListenConfig{
		EnablePrefork: true,
	})
	if err != nil {
		fmt.Print(fmt.Errorf("app.Listen: %+v\n", err.Error()))
		os.Exit(0)
	}
}
