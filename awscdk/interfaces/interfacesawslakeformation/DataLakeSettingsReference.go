package interfacesawslakeformation


// A reference to a DataLakeSettings resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   dataLakeSettingsReference := &DataLakeSettingsReference{
//   	CatalogId: jsii.String("catalogId"),
//   	UniqueId: jsii.String("uniqueId"),
//   }
//
type DataLakeSettingsReference struct {
	// The CatalogId of the DataLakeSettings resource.
	CatalogId *string `field:"required" json:"catalogId" yaml:"catalogId"`
	// The UniqueId of the DataLakeSettings resource.
	UniqueId *string `field:"required" json:"uniqueId" yaml:"uniqueId"`
}

