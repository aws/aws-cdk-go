package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Attributes for referencing an existing space.
//
// Example:
//   byArn := cloudwatch.Space_FromSpaceArn(this, jsii.String("ByArn"), jsii.String("arn:aws:cloudwatch:us-east-1:123456789012:space/abcd1234-5678-90ab-cdef-1234567890ab"))
//   withDomain := cloudwatch.Space_FromSpaceAttributes(this, jsii.String("WithDomain"), &SpaceAttributes{
//   	SpaceArn: jsii.String("arn:aws:cloudwatch:us-east-1:123456789012:space/abcd1234-5678-90ab-cdef-1234567890ab"),
//   	DomainId: jsii.String("d-abc456"),
//   })
//
type SpaceAttributes struct {
	// The ARN of the space.
	SpaceArn *string `field:"required" json:"spaceArn" yaml:"spaceArn"`
	// The ID of the domain that contains the space.
	// Default: - the domain ID is not known.
	//
	DomainId *string `field:"optional" json:"domainId" yaml:"domainId"`
	// The customer managed key of the space.
	// Default: - no key.
	//
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
}

