package awsmgn


// Maps a source CIDR range to the corresponding target CIDR range to use in the target network.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cidrMappingProperty := &CidrMappingProperty{
//   	OriginalCidr: jsii.String("originalCidr"),
//   	UpdatedCidr: jsii.String("updatedCidr"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mgn-networkmigrationdefinition-cidrmapping.html
//
type CfnNetworkMigrationDefinitionPropsMixin_CidrMappingProperty struct {
	// The original CIDR range in the source network.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mgn-networkmigrationdefinition-cidrmapping.html#cfn-mgn-networkmigrationdefinition-cidrmapping-originalcidr
	//
	OriginalCidr *string `field:"optional" json:"originalCidr" yaml:"originalCidr"`
	// The updated CIDR range to use in the target network.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mgn-networkmigrationdefinition-cidrmapping.html#cfn-mgn-networkmigrationdefinition-cidrmapping-updatedcidr
	//
	UpdatedCidr *string `field:"optional" json:"updatedCidr" yaml:"updatedCidr"`
}

