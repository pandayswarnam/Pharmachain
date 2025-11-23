package chaincode

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

// SmartContract provides functions for managing an Asset
type SmartContract struct {
	contractapi.Contract
}

// Asset describes basic details of what makes up a simple asset
// Insert struct field in alphabetic order => to achieve determinism across languages
// golang keeps the order when marshal to json but doesn't order automatically
type Asset struct {
    Location      string `json:"Location"`
    Temperature   int    `json:"Temperature"`
    MedicineName  string `json:"MedicineName"`
    PersonName    string `json:"PersonName"`
    ID            string `json:"ID"`
}


// InitLedger adds a base set of assets to the ledger
	func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
    assets := []Asset{
        {ID: "asset1", Location: "WarehouseA", Temperature: 21, MedicineName: "Paracetamol", PersonName: "Tomoko"},
        {ID: "asset2", Location: "HospitalB", Temperature: 18, MedicineName: "Ibuprofen", PersonName: "Brad"},
        {ID: "asset3", Location: "ClinicX", Temperature: 20, MedicineName: "Aspirin", PersonName: "Jin Soo"},
        {ID: "asset4", Location: "PharmacyC", Temperature: 23, MedicineName: "Metformin", PersonName: "Max"},
        {ID: "asset5", Location: "DepotY", Temperature: 17, MedicineName: "Amoxicillin", PersonName: "Adriana"},
        {ID: "asset6", Location: "WarehouseA", Temperature: 22, MedicineName: "Atorvastatin", PersonName: "Michel"},
    }

    for _, asset := range assets {
        assetJSON, err := json.Marshal(asset)
        if err != nil {
            return err
        }
        err = ctx.GetStub().PutState(asset.ID, assetJSON)
        if err != nil {
            return fmt.Errorf("failed to put to world state. %v", err)
        }
    }
    return nil
}


// CreateAsset issues a new asset to the world state with given details.
func (s *SmartContract) CreateAsset(ctx contractapi.TransactionContextInterface, id, location, medicineName, personName string, temperature int) error {
    exists, err := s.AssetExists(ctx, id)
    if err != nil {
        return err
    }
    if exists {
        return fmt.Errorf("the asset %s already exists", id)
    }

    asset := Asset{
        ID:           id,
        Location:     location,
        Temperature:  temperature,
        MedicineName: medicineName,
        PersonName:   personName,
    }
    assetJSON, err := json.Marshal(asset)
    if err != nil {
        return err
    }

    return ctx.GetStub().PutState(id, assetJSON)
}


// ReadAsset returns the asset stored in the world state with given id.
func (s *SmartContract) ReadAsset(ctx contractapi.TransactionContextInterface, id string) (*Asset, error) {
    assetJSON, err := ctx.GetStub().GetState(id)
    if err != nil {
        return nil, fmt.Errorf("failed to read from world state: %v", err)
    }
    if assetJSON == nil {
        return nil, fmt.Errorf("the asset %s does not exist", id)
    }

    var asset Asset
    err = json.Unmarshal(assetJSON, &asset)
    if err != nil {
        return nil, err
    }
    return &asset, nil
}


// UpdateAsset updates an existing asset in the world state with provided parameters.
func (s *SmartContract) UpdateAsset(ctx contractapi.TransactionContextInterface, id, location, medicineName, personName string, temperature int) error {
    exists, err := s.AssetExists(ctx, id)
    if err != nil {
        return err
    }
    if !exists {
        return fmt.Errorf("the asset %s does not exist", id)
    }

    asset := Asset{
        ID:           id,
        Location:     location,
        Temperature:  temperature,
        MedicineName: medicineName,
        PersonName:   personName,
    }
    assetJSON, err := json.Marshal(asset)
    if err != nil {
        return err
    }

    return ctx.GetStub().PutState(id, assetJSON)
}


// DeleteAsset deletes an given asset from the world state.
func (s *SmartContract) DeleteAsset(ctx contractapi.TransactionContextInterface, id string) error {
	exists, err := s.AssetExists(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("the asset %s does not exist", id)
	}

	return ctx.GetStub().DelState(id)
}

// AssetExists returns true when asset with given ID exists in world state
func (s *SmartContract) AssetExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	assetJSON, err := ctx.GetStub().GetState(id)
	if err != nil {
		return false, fmt.Errorf("failed to read from world state: %v", err)
	}

	return assetJSON != nil, nil
}

// TransferAsset updates the owner field of asset with given id in world state, and returns the old owner.
func (s *SmartContract) TransferAsset(ctx contractapi.TransactionContextInterface, id, newPersonName string) (string, error) {
    asset, err := s.ReadAsset(ctx, id)
    if err != nil {
        return "", err
    }

    oldPersonName := asset.PersonName
    asset.PersonName = newPersonName

    assetJSON, err := json.Marshal(asset)
    if err != nil {
        return "", err
    }
    err = ctx.GetStub().PutState(id, assetJSON)
    if err != nil {
        return "", err
    }

    return oldPersonName, nil
}


// GetAllAssets returns all assets found in world state
func (s *SmartContract) GetAllAssets(ctx contractapi.TransactionContextInterface) ([]*Asset, error) {
	// range query with empty string for startKey and endKey does an
	// open-ended query of all assets in the chaincode namespace.
	resultsIterator, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil {
		return nil, err
	}
	defer resultsIterator.Close()

	var assets []*Asset
	for resultsIterator.HasNext() {
		queryResponse, err := resultsIterator.Next()
		if err != nil {
			return nil, err
		}

		var asset Asset
		err = json.Unmarshal(queryResponse.Value, &asset)
		if err != nil {
			return nil, err
		}
		assets = append(assets, &asset)
	}

	return assets, nil
}
