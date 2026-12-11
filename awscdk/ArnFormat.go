package awscdk


// An enum representing the various ARN formats that different services use.
//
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
type ArnFormat string

const (
	// This represents a format where there is no 'resourceName' part.
	//
	// This format is used for S3 resources,
	// like 'arn:aws:s3:::bucket'.
	// Everything after the last colon is considered the 'resource',
	// even if it contains slashes,
	// like in 'arn:aws:s3:::bucket/object.zip'.
	ArnFormat_NO_RESOURCE_NAME ArnFormat = "NO_RESOURCE_NAME"
	// This represents a format where the 'resource' and 'resourceName' parts are separated with a colon.
	//
	// Like in: 'arn:aws:service:region:account:resource:resourceName'.
	// Everything after the last colon is considered the 'resourceName',
	// even if it contains slashes,
	// like in 'arn:aws:apigateway:region:account:resource:/test/mydemoresource/*'.
	ArnFormat_COLON_RESOURCE_NAME ArnFormat = "COLON_RESOURCE_NAME"
	// This represents a format where the 'resource' and 'resourceName' parts are separated with a slash.
	//
	// Like in: 'arn:aws:service:region:account:resource/resourceName'.
	// Everything after the separating slash is considered the 'resourceName',
	// even if it contains colons,
	// like in 'arn:aws:cognito-sync:region:account:identitypool/us-east-1:1a1a1a1a-ffff-1111-9999-12345678:bla'.
	ArnFormat_SLASH_RESOURCE_NAME ArnFormat = "SLASH_RESOURCE_NAME"
	// This represents a format where the 'resource' and 'resourceName' parts are separated with a slash, but there is also an additional slash after the colon separating 'account' from 'resource'.
	//
	// Like in: 'arn:aws:service:region:account:/resource/resourceName'.
	// Note that the leading slash is _not_ included in the parsed 'resource' part.
	ArnFormat_SLASH_RESOURCE_SLASH_RESOURCE_NAME ArnFormat = "SLASH_RESOURCE_SLASH_RESOURCE_NAME"
)

