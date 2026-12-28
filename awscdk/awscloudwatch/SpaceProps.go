package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Properties for a CloudWatch Omni space.
//
// Example:
//   var domain Domain
//
//
//   cloudwatch.NewSpace(this, jsii.String("Space"), &SpaceProps{
//   	Domain: cloudwatch.DomainIdentifier_FromDomain(domain),
//   	SpaceName: jsii.String("observability"),
//   	DataAccessRole: iam.Role_FromRoleArn(this, jsii.String("DataAccessRole"), jsii.String("arn:aws:iam::123456789012:role/MySpaceDataAccessRole")),
//   })
//
type SpaceProps struct {
	// The domain that contains the space: an account domain or an organization domain.
	//
	// Create-only. A change to it fails the deployment, because the replacement space is created
	// before the old one is deleted and an account has at most one space per Region.
	Domain DomainIdentifier `field:"required" json:"domain" yaml:"domain"`
	// The name of the space, 3 to 64 lowercase letters, digits and single hyphens.
	//
	// Updatable in place.
	SpaceName *string `field:"required" json:"spaceName" yaml:"spaceName"`
	// The role that Amazon Bedrock AgentCore assumes for online evaluation of the space's telemetry.
	//
	// The construct passes the role through and does not change it. Updatable in place.
	// Default: - no evaluation role.
	//
	AgentCoreEvaluationRole interfacesawsiam.IRoleRef `field:"optional" json:"agentCoreEvaluationRole" yaml:"agentCoreEvaluationRole"`
	// The role that CloudWatch Omni assumes for the space's data access.
	//
	// The role must trust `cloudwatch.amazonaws.com` and have the AWS managed policy
	// `CloudWatchOmniSpaceAccessPolicy` or equivalent permissions.
	// Create-only. A change to it, including between the default role and a supplied one, fails the
	// deployment, because the replacement space is created before the old one is deleted and an
	// account has at most one space per Region.
	// Default: - a role trusted by `cloudwatch.amazonaws.com` for the stack's account, with
	// `CloudWatchOmniSpaceAccessPolicy` attached.
	//
	DataAccessRole interface{ interfacesawsiam.IRoleRef;awsiam.IGrantable } `field:"optional" json:"dataAccessRole" yaml:"dataAccessRole"`
	// The customer managed key that encrypts the space's data.
	//
	// For a key defined in the app, the construct lets CloudWatch use the key through the key policy,
	// grants the data access role the use of the key, and tags the key with `cw-omni=true`. A
	// referenced key gets none of these, and neither does a data access role imported with
	// `mutable: false` for an L2 key. Must be a key, not an alias, and a `CfnKey` must have an explicit
	// `keyPolicy`.
	//
	// Removing the key from an existing space moves the space to an AWS owned key.
	// Default: - an AWS owned key.
	//
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// What happens to the space when it is removed from the stack or the stack is deleted.
	// Default: RemovalPolicy.RETAIN
	//
	RemovalPolicy awscdk.RemovalPolicy `field:"optional" json:"removalPolicy" yaml:"removalPolicy"`
	// Tags for the space.
	//
	// Updatable in place.
	// Default: - no tags.
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

