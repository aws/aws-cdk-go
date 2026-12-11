package awsobservabilityadmin

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsiam"
)

// Attributes for referencing an existing dataset integration.
//
// Example:
//   var role IRole
//
//
//   byArn := observabilityadmin.DatasetIntegration_FromDatasetIntegrationArn(this, jsii.String("ByArn"), jsii.String("arn:aws:observabilityadmin:us-east-1:123456789012:dataset-integration/default"))
//
//   withRole := observabilityadmin.DatasetIntegration_FromDatasetIntegrationAttributes(this, jsii.String("WithRole"), &DatasetIntegrationAttributes{
//   	DatasetIntegrationArn: jsii.String("arn:aws:observabilityadmin:us-east-1:123456789012:dataset-integration/default"),
//   	Role: Role,
//   })
//
type DatasetIntegrationAttributes struct {
	// The ARN of the dataset integration.
	DatasetIntegrationArn *string `field:"required" json:"datasetIntegrationArn" yaml:"datasetIntegrationArn"`
	// The execution role that the dataset integration uses.
	// Default: - no role.
	//
	Role interface{ interfacesawsiam.IRoleRef;awsiam.IGrantable } `field:"optional" json:"role" yaml:"role"`
}

