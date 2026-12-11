package awsodb


// A contact to receive notification from Oracle about maintenance updates.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   customerContactProperty := &CustomerContactProperty{
//   	Email: jsii.String("email"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-customercontact.html
//
type CfnAutonomousDatabasePropsMixin_CustomerContactProperty struct {
	// The email address of the contact.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-customercontact.html#cfn-odb-autonomousdatabase-customercontact-email
	//
	Email *string `field:"optional" json:"email" yaml:"email"`
}

