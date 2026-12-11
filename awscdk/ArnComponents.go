package awscdk


// Example:
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//
//   stack := awscdk.Newstack()
//   myBucket := s3.NewBucket(this, jsii.String("myBucket"))
//   s3Origin := origins.NewS3Origin(myBucket)
//   distribution := cloudfront.NewDistribution(this, jsii.String("myDist"), &DistributionProps{
//   	DefaultBehavior: &BehaviorOptions{
//   		Origin: s3Origin,
//   	},
//   })
//
//   // Construct the bucket policy statement
//   distributionArn := stack.FormatArn(&ArnComponents{
//   	Service: jsii.String("cloudfront"),
//   	Region: jsii.String(""),
//   	Resource: jsii.String("distribution"),
//   	ResourceName: distribution.DistributionId,
//   	ArnFormat: cdk.ArnFormat_SLASH_RESOURCE_NAME,
//   })
//
//   cloudfrontSP := iam.NewServicePrincipal(jsii.String("cloudfront.amazonaws.com"))
//
//   oacBucketPolicyStatement := iam.NewPolicyStatement(&PolicyStatementProps{
//   	Effect: iam.Effect_ALLOW,
//   	Principals: &[]IPrincipal{
//   		cloudfrontSP,
//   	},
//   	Actions: &[]*string{
//   		jsii.String("s3:GetObject"),
//   	},
//   	Resources: &[]*string{
//   		myBucket.ArnForObjects(jsii.String("*")),
//   	},
//   	Conditions: map[string]interface{}{
//   		"StringEquals": map[string]*string{
//   			"AWS:SourceArn": distributionArn,
//   		},
//   	},
//   })
//
//   // Add statement to bucket policy
//   myBucket.AddToResourcePolicy(oacBucketPolicyStatement)
//
type ArnComponents struct {
	// Resource type (e.g. "table", "autoScalingGroup", "certificate"). For some resource types, e.g. S3 buckets, this field defines the bucket name.
	Resource *string `field:"required" json:"resource" yaml:"resource"`
	// The service namespace that identifies the AWS product (for example, 's3', 'iam', 'codepipeline').
	Service *string `field:"required" json:"service" yaml:"service"`
	// The ID of the AWS account that owns the resource, without the hyphens.
	//
	// For example, 123456789012. Note that the ARNs for some resources don't
	// require an account number, so this component might be omitted.
	// Default: The account the stack is deployed to.
	//
	Account *string `field:"optional" json:"account" yaml:"account"`
	// The specific ARN format to use for this ARN value.
	// Default: - ':' when `arnFormat` is `COLON_RESOURCE_NAME`, '/' otherwise.
	// The deprecated `sep` property takes precedence when specified.
	//
	ArnFormat ArnFormat `field:"optional" json:"arnFormat" yaml:"arnFormat"`
	// The partition that the resource is in.
	//
	// For standard AWS regions, the
	// partition is aws. If you have resources in other partitions, the
	// partition is aws-partitionname. For example, the partition for resources
	// in the China (Beijing) region is aws-cn.
	// Default: The AWS partition the stack is deployed to.
	//
	Partition *string `field:"optional" json:"partition" yaml:"partition"`
	// The region the resource resides in.
	//
	// Note that the ARNs for some resources
	// do not require a region, so this component might be omitted.
	// Default: The region the stack is deployed to.
	//
	Region *string `field:"optional" json:"region" yaml:"region"`
	// Resource name or path within the resource (i.e. S3 bucket object key) or a wildcard such as ``"*"``. This is service-dependent.
	ResourceName *string `field:"optional" json:"resourceName" yaml:"resourceName"`
}

