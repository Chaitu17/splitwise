package main

import (
	"fmt"
)

type UserManager struct {
	users map[int64]User
	runningID int64
}

type User struct {
	ID   int64
	Name string
}

type UserGroup struct {
	ID      int64
	Name    string
	Members []User
}

type Expense struct {
	ID       int64
	GroupID  int64
	Title    string
	Amount   float64
	Owner    User
	Type     ExpenseType
	ShareMap map[int64]float64 // key is User ID, value is the share amount
}

type ExpenseType string

const (
	ExpenseTypeEqual      ExpenseType = "equal"
	ExpenseTypeExact      ExpenseType = "exact"
	ExpenseTypePercentage ExpenseType = "percentage"
)

type UserService interface {
	CreateUser(name string) User
}

func NewUserManager() *UserManager {
	return &UserManager{
		users: make(map[int64]User),
	}
}

func (um *UserManager) CreateUser(name string) User {
	user := User{
		ID:   um.runningID + 1,
		Name: name,
	}

	um.runningID++
	um.users[user.ID] = user
	return user
}

type EqualSplitStrategy struct {
	Amount float64
}

type ExactSplitStrategy struct {
	Amount float64
}

type PercentageSplitStrategy struct {
	Percentage float64
}

func (ess *EqualSplitStrategy) CalculateShare(totalAmount float64, members []User) map[int64]float64 {
	share := totalAmount / float64(len(members))
	shareMap := make(map[int64]float64)
	for _, member := range members {
		shareMap[member.ID] = share
		fmt.Println("shareMap", shareMap)
	}

	return shareMap
}

func (exs *ExactSplitStrategy) CalculateShare(totalAmount float64, exactAmounts []float64, members []User) map[int64]float64, error {
	shareMap := make(map[int64]float64)
	sumExactAmounts := 0.0
	for _, amount := range exactAmounts {
		sumExactAmounts += amount
	}

	if sumExactAmounts != totalAmount {
		fmt.Println("Warning: Sum of exact amounts does not match total amount")
	}

	for i, member := range members {
		shareMap[member.ID] = exactAmounts[i]
	}

	return shareMap
}

func (pss *PercentageSplitStrategy) CalculateShare(totalAmount float64, percentages []float64, members []User) map[int64]float64 {
	shareMap := make(map[int64]float64)
	for i, member := range members {
		shareMap[member.ID] = totalAmount * percentages[i] / 100
	}

	return shareMap
}

type ExpenseService interface {
	CreateExpense(groupID, title string, amount float64, owner User, expenseType ExpenseType) Expense
}

type ExpenseManager struct {
	expenses    map[int64]Expense
	userManager *UserManager
}

func NewExpenseManager() *ExpenseManager {
	return &ExpenseManager{
		expenses:    make(map[int64]Expense),
		userManager: NewUserManager(),
	}
}

// implemented strategy pattern to decide which split algorithm to use based on expense type
func ExpenseTypeStrategy(expenseType ExpenseType, amount float64, participants []User, exactAmounts []float64, percentages []float64) map[int64]float64 {
	switch expenseType {
	case ExpenseTypeEqual:
		return (&EqualSplitStrategy{Amount: amount}).CalculateShare(amount, participants)
	case ExpenseTypeExact:
		return (&ExactSplitStrategy{Amount: amount}).CalculateShare(amount, exactAmounts, participants)
	case ExpenseTypePercentage:
		return (&PercentageSplitStrategy{Percentage: 0}).CalculateShare(amount, percentages, participants)
	default:
		return nil
	}
}

func (em *ExpenseManager) CreateExpense(groupID int64, title string, amount float64, owner User, expenseType ExpenseType, participants []User, exactAmounts []float64, percentages []float64) Expense {
	id := int64(len(em.expenses) + 1)

	expense := Expense{
		ID:       id,
		GroupID:  groupID,
		Title:    title,
		Amount:   amount,
		Owner:    owner,
		Type:     expenseType,
		ShareMap: ExpenseTypeStrategy(expenseType, amount, participants, exactAmounts, percentages),
	}

	em.expenses[expense.ID] = expense
	return expense
}

type UserGroupService interface {
	CreateUserGroup(name string, members []User) UserGroup
	GetAllUserBalances() map[int64]float64
	GetUserBalance(userID int64) float64
	GetUserBalanceByGroupID(userID int64, groupID int64) float64
}

type UserGroupManager struct {
	groups         map[int64]UserGroup
	expenseManager *ExpenseManager
	userManager    *UserManager
}

func (um *UserManager) usersToSlice() []User {
	users := make([]User, 0, len(um.users))
	for _, user := range um.users {
		users = append(users, user)
	}

	return users
}

func NewUserGroupManager() *UserGroupManager {
	return &UserGroupManager{
		groups:         make(map[int64]UserGroup),
		expenseManager: NewExpenseManager(),
		userManager:    NewUserManager(),
	}
}

func (ugm *UserGroupManager) CreateUserGroup(name string, members []User) UserGroup {
	id := int64(len(ugm.groups) + 1)
	group := UserGroup{
		ID:      id,
		Name:    name,
		Members: members,
	}

	ugm.groups[group.ID] = group
	return group
}

func (ugm *UserGroupManager) GetUserBalance(userID int64) float64 {
	balance := 0.0
	for _, group := range ugm.groups {
		for _, member := range group.Members {
			if member.ID == userID {
				// Calculate balance for this user in the group
				// This is a placeholder, actual calculation would depend on expenses+
				for _, expense := range ugm.expenseManager.expenses {
					if expense.GroupID == group.ID {
						if expense.Owner.ID == userID {
							balance += expense.Amount
						} else if share, ok := expense.ShareMap[userID]; ok {
							balance -= share
						}
					}
				}
			}
		}
	}

	return balance
}

func (ugm *UserGroupManager) GetUserBalanceByGroupID(userID int64, groupID int64) float64 {
	balance := 0.0
	group, exists := ugm.groups[groupID]
	if !exists {
		return balance
	}

	for _, member := range group.Members {
		if member.ID == userID {
			for _, expense := range ugm.expenseManager.expenses {
				if expense.GroupID == group.ID {
					if expense.Owner.ID == userID {
						balance += expense.Amount
					} else if share, ok := expense.ShareMap[userID]; ok {
						balance -= share
					}
				}
			}
		}
	}

	return balance
}

func (ugm *UserGroupManager) GetAllUserBalances() map[int64]float64 {
	balances := make(map[int64]float64)
	for _, group := range ugm.groups {
		for _, member := range group.Members {
			balances[member.ID] = ugm.GetUserBalance(member.ID)
		}
	}

	return balances
}

func main() {
	ugm := NewUserGroupManager()
	user1 := ugm.userManager.CreateUser("Alice")
	user2 := ugm.userManager.CreateUser("Bob")
	user3 := ugm.userManager.CreateUser("Charlie")
	user4 := ugm.userManager.CreateUser("David")
	group := ugm.CreateUserGroup("Friends", []User{user1, user2, user3, user4})
	fmt.Println("User1 Balance:", ugm.GetUserBalance(user1.ID))
	fmt.Println("User2 Balance:", ugm.GetUserBalance(user2.ID))
	fmt.Println("User3 Balance:", ugm.GetUserBalance(user3.ID))
	fmt.Println("User4 Balance:", ugm.GetUserBalance(user4.ID))
	fmt.Println("User1 Balance by Group:", ugm.GetUserBalanceByGroupID(user1.ID, group.ID))
	fmt.Println("User2 Balance by Group:", ugm.GetUserBalanceByGroupID(user2.ID, group.ID))
	fmt.Println("User3 Balance by Group:", ugm.GetUserBalanceByGroupID(user3.ID, group.ID))
	fmt.Println("User4 Balance by Group:", ugm.GetUserBalanceByGroupID(user4.ID, group.ID))

	fmt.Println("All User Balances:", ugm.GetAllUserBalances())

	expense := ugm.expenseManager.CreateExpense(group.ID, "food", 100, user1, ExpenseTypeEqual, []User{user1, user2}, nil, nil)
	fmt.Println("User1 Balance after expense:", ugm.GetUserBalance(user1.ID))
	fmt.Println("User2 Balance after expense:", ugm.GetUserBalance(user2.ID))
	fmt.Println("User3 Balance after expense:", ugm.GetUserBalance(user3.ID))
	fmt.Println("User4 Balance after expense:", ugm.GetUserBalance(user4.ID))

	fmt.Println("User1 Balance in Group after expense:", ugm.GetUserBalanceByGroupID(user1.ID, group.ID))
	fmt.Println("User2 Balance in Group after expense:", ugm.GetUserBalanceByGroupID(user2.ID, group.ID))
	fmt.Println("User3 Balance in Group after expense:", ugm.GetUserBalanceByGroupID(user3.ID, group.ID))
	fmt.Println("User4 Balance in Group after expense:", ugm.GetUserBalanceByGroupID(user4.ID, group.ID))

	fmt.Println("All User Balances after expense:", ugm.GetAllUserBalances())

	fmt.Println("Expense Details:", expense)

	expense2 := ugm.expenseManager.CreateExpense(group.ID, "transport", 50, user2, ExpenseTypeEqual, []User{user1, user2}, nil, nil)
	fmt.Println("User1 Balance after second expense:", ugm.GetUserBalance(user1.ID))
	fmt.Println("User2 Balance after second expense:", ugm.GetUserBalance(user2.ID))
	fmt.Println("User3 Balance after second expense:", ugm.GetUserBalance(user3.ID))
	fmt.Println("User4 Balance after second expense:", ugm.GetUserBalance(user4.ID))

	fmt.Println("User1 Balance in Group after second expense:", ugm.GetUserBalanceByGroupID(user1.ID, group.ID))
	fmt.Println("User2 Balance in Group after second expense:", ugm.GetUserBalanceByGroupID(user2.ID, group.ID))
	fmt.Println("User3 Balance in Group after second expense:", ugm.GetUserBalanceByGroupID(user3.ID, group.ID))
	fmt.Println("User4 Balance in Group after second expense:", ugm.GetUserBalanceByGroupID(user4.ID, group.ID))

	fmt.Println("All User Balances after second expense:", ugm.GetAllUserBalances())
	fmt.Println("Expense2 Details:", expense2)
}
