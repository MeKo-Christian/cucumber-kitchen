Feature: Timed Gameplay
  As a player
  I want to complete dishes within time limits
  So that I can maximize my score under pressure

  Background:
    Given I have a fresh game session
    And the dictionary is loaded

  Scenario: Game timer starts at 5 minutes
    When I start a timed game session
    Then the game timer should be set to 300 seconds
    And the game timer should be running

  Scenario: Dish timer starts at 30 seconds per dish
    When I start a timed game session
    Then the dish timer should be set to 30 seconds
    And the dish timer should be running

  Scenario: A random dish is ordered at game start
    When I start a timed game session
    Then I should see a dish order
    And the order should be a valid recipe

  Scenario: Completing a dish with all basic ingredients gives full points
    Given I start a timed game session
    And the current order is "Pickled Cucumbers" requiring "cucumber, vinegar, salt"
    When I submit ingredients "cucumber, vinegar, salt"
    And 20 seconds remain on the dish timer
    Then I should earn 10 base points
    And I should earn 5 time bonus points
    And my total score should be 15 points
    And the dish should be marked as completed

  Scenario: Completing a dish with basic + optional ingredients gives bonus points
    Given I start a timed game session
    And the current order is "Pickled Cucumbers" requiring "cucumber, vinegar, salt"
    When I submit ingredients "cucumber, vinegar, salt, sugar, garlic"
    And 20 seconds remain on the dish timer
    Then I should earn 10 base points
    And I should earn 4 points for optional ingredients
    And I should earn 5 time bonus points
    And my total score should be 19 points

  Scenario: Missing one basic ingredient gives half points
    Given I start a timed game session
    And the current order is "Pickled Cucumbers" requiring "cucumber, vinegar, salt"
    When I submit ingredients "cucumber, vinegar"
    And 20 seconds remain on the dish timer
    Then I should earn 5 base points
    And I should earn 0 time bonus points
    And my total score should be 5 points

  Scenario: Missing multiple basic ingredients gives zero points
    Given I start a timed game session
    And the current order is "Pickled Cucumbers" requiring "cucumber, vinegar, salt"
    When I submit ingredients "cucumber"
    And 20 seconds remain on the dish timer
    Then I should earn 0 points
    And my total score should be 0 points

  Scenario: Time bonus only awarded with more than 15 seconds remaining
    Given I start a timed game session
    And the current order is "Pickled Cucumbers" requiring "cucumber, vinegar, salt"
    When I submit ingredients "cucumber, vinegar, salt"
    And 10 seconds remain on the dish timer
    Then I should earn 10 base points
    And I should earn 0 time bonus points
    And my total score should be 10 points

  Scenario: No time bonus when exactly 15 seconds remain
    Given I start a timed game session
    And the current order is "Pickled Cucumbers" requiring "cucumber, vinegar, salt"
    When I submit ingredients "cucumber, vinegar, salt"
    And 15 seconds remain on the dish timer
    Then I should earn 10 base points
    And I should earn 0 time bonus points

  Scenario: Dish timer resets after completing a dish
    Given I start a timed game session
    And the current order is "Pickled Cucumbers" requiring "cucumber, vinegar, salt"
    When I submit ingredients "cucumber, vinegar, salt"
    And 20 seconds remain on the dish timer
    Then the dish timer should reset to 30 seconds
    And a new dish should be ordered

  Scenario: New order is given immediately after dish completion
    Given I start a timed game session
    And the current order is "Pickled Cucumbers" requiring "cucumber, vinegar, salt"
    When I submit ingredients "cucumber, vinegar, salt"
    And 20 seconds remain on the dish timer
    Then I should see a new dish order
    And the new order should be different or the same recipe

  Scenario: Dish timer expiration moves to next order without points
    Given I start a timed game session
    And the current order is "Pickled Cucumbers" requiring "cucumber, vinegar, salt"
    When the dish timer expires
    Then I should earn 0 points
    And a new dish should be ordered
    And the dish timer should reset to 30 seconds

  Scenario: Game timer expiration ends the game
    Given I start a timed game session
    When the game timer expires
    Then the game should end
    And I should see the final score
    And I should see game statistics

  Scenario: Dishes attempted counter increases with each order
    Given I start a timed game session
    When I receive the first order
    Then dishes attempted should be 1
    When I complete the dish and receive another order
    Then dishes attempted should be 2

  Scenario: Dishes completed counter only increases on successful completion
    Given I start a timed game session
    When I complete 3 dishes successfully
    And I fail 2 dishes
    Then dishes completed should be 3
    And dishes attempted should be 5

  Scenario: Best combo tracks the highest single dish score
    Given I start a timed game session
    When I complete a dish for 10 points
    Then best combo should be 10
    When I complete a dish for 19 points
    Then best combo should be 19
    When I complete a dish for 12 points
    Then best combo should remain 19

  Scenario: Success rate is calculated correctly
    Given I start a timed game session
    When I complete 7 dishes successfully
    And I fail 3 dishes
    Then the success rate should be 70 percent

  Scenario: Progressive difficulty - early game gives easy recipes
    Given I start a timed game session
    And my score is 10 points
    When a new dish is ordered with progressive difficulty
    Then the order should have 3 or fewer basic ingredients

  Scenario: Progressive difficulty - mid game mixes easy and medium recipes
    Given I start a timed game session
    And my score is 40 points
    When a new dish is ordered with progressive difficulty
    Then the order should have 4 or fewer basic ingredients

  Scenario: Progressive difficulty - late game can give any recipe
    Given I start a timed game session
    And my score is 70 points
    When a new dish is ordered with progressive difficulty
    Then the order can have any number of basic ingredients

  Scenario: Submitting wrong dish gives zero points
    Given I start a timed game session
    And the current order is "Pickled Cucumbers" requiring "cucumber, vinegar, salt"
    When I submit ingredients "cucumber, tomato, oil"
    And 20 seconds remain on the dish timer
    Then I should earn 0 points
    And the dish should not be marked as completed

  Scenario: Game tracks total time bonus points
    Given I start a timed game session
    When I complete 3 dishes with time bonuses
    Then total time bonus should be 15 points

  Scenario: Completing multiple dishes accumulates score
    Given I start a timed game session
    When I complete "Pickled Cucumbers" for 15 points
    And I complete "Cucumber Salad" for 12 points
    And I complete "Pickled Cucumbers" for 10 points
    Then my total score should be 37 points
