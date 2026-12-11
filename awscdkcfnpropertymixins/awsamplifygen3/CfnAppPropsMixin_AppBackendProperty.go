package awsamplifygen3


// The app's backend.
//
// An empty object adds a backend with default settings. Removing it deletes the backend and its data.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   appBackendProperty := &AppBackendProperty{
//   	MigrationsDirectory: jsii.String("migrationsDirectory"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-appbackend.html
//
type CfnAppPropsMixin_AppBackendProperty struct {
	// Where the migration files are, as a path from the root of the source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-appbackend.html#cfn-amplifygen3-app-appbackend-migrationsdirectory
	//
	MigrationsDirectory *string `field:"optional" json:"migrationsDirectory" yaml:"migrationsDirectory"`
}

